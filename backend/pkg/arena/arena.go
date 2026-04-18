package arena

import (
	"encoding/json"
	"fmt"
	"llm-arena/pkg/llm"
	"net/http"
	"strings"
	"time"
)

// ParticipantConfig defines one debater
type ParticipantConfig struct {
	Name         string `json:"name"`
	BaseURL      string `json:"baseUrl"`
	APIKey       string `json:"apiKey"`
	Model        string `json:"model"`
	SystemPrompt string `json:"systemPrompt"`
	Referer      string `json:"referer"`
}

// DebateRequest defines the payload to start a debate
type DebateRequest struct {
	Topic        string            `json:"topic"`
	Rounds       int               `json:"rounds"` // Optional limit
	ParticipantA ParticipantConfig `json:"participantA"`
	ParticipantB ParticipantConfig `json:"participantB"`
}

// SSEServer handles the streaming response
type SSEServer struct {
	w       http.ResponseWriter
	flusher http.Flusher
}

// NewSSEServer checks if flushing is supported and returns wrapper
func NewSSEServer(w http.ResponseWriter) (*SSEServer, error) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return nil, fmt.Errorf("streaming not supported")
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*") // Adjust for prod

	return &SSEServer{w: w, flusher: flusher}, nil
}

// SendEvent sends a JSON event to the client
func (s *SSEServer) SendEvent(eventType string, data interface{}) {
	payload, _ := json.Marshal(data)
	fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", eventType, payload)
	s.flusher.Flush()
}

// RunDebate executes the debate loop
func RunDebate(req DebateRequest, sse *SSEServer) {
	// Initialize Clients
	clientA := llm.NewClient(llm.Config{
		BaseURL: req.ParticipantA.BaseURL,
		APIKey:  req.ParticipantA.APIKey,
		Model:   req.ParticipantA.Model,
		Referer: req.ParticipantA.Referer,
	})

	clientB := llm.NewClient(llm.Config{
		BaseURL: req.ParticipantB.BaseURL,
		APIKey:  req.ParticipantB.APIKey,
		Model:   req.ParticipantB.Model,
		Referer: req.ParticipantB.Referer,
	})

	// Shared History
	// We track the conversation as a series of exchanges
	conversationHistory := []string{}

	// Max rounds safety break
	maxRounds := req.Rounds
	if maxRounds == 0 {
		maxRounds = 10
	}

	// Loop
	for i := 0; i < maxRounds; i++ {
		// Determine Speaker
		var currentClient *llm.Client
		var currentName string
		var currentSystemPrompt string
		var roleTag string // Just for ID in frontend

		if i%2 == 0 {
			currentClient = clientA
			currentName = req.ParticipantA.Name
			currentSystemPrompt = req.ParticipantA.SystemPrompt
			roleTag = "A"
		} else {
			currentClient = clientB
			currentName = req.ParticipantB.Name
			currentSystemPrompt = req.ParticipantB.SystemPrompt
			roleTag = "B"
		}

		fmt.Printf("[DEBATE] Round %d: %s (%s) is speaking\n", i, currentName, roleTag)

		// Construct Messages for this turn
		// System prompt includes both the debate topic and the speaker's persona
		systemPrompt := fmt.Sprintf("The topic of the debate is: %s\n\n%s", req.Topic, currentSystemPrompt)

		turnMessages := []llm.Message{
			{Role: "system", Content: systemPrompt},
		}

		// Build conversation context from history
		if len(conversationHistory) == 0 {
			// First turn: give opening instruction
			turnMessages = append(turnMessages, llm.Message{
				Role:    "user",
				Content: "Please begin the debate with your opening statement.",
			})
			fmt.Printf("[DEBATE] First turn prompt: 'Please begin the debate...'\n")
		} else {
			// Add previous exchanges as context
			// The last message in history is what the OTHER debater just said
			lastMessage := conversationHistory[len(conversationHistory)-1]
			fmt.Printf("[DEBATE] Context for %s: Last message from opponent (length %d): %s...\n",
				currentName, len(lastMessage),
				func() string {
					if len(lastMessage) > 50 {
						return lastMessage[:50]
					}
					return lastMessage
				}())
			turnMessages = append(turnMessages, llm.Message{
				Role:    "user",
				Content: lastMessage,
			})
		}

		// Debug: Print the full message context being sent to LLM
		fmt.Printf("[DEBATE] === Messages sent to %s (%s) ===\n", currentName, roleTag)
		for idx, msg := range turnMessages {
			contentPreview := msg.Content
			if len(contentPreview) > 100 {
				contentPreview = contentPreview[:100] + "..."
			}
			fmt.Printf("[DEBATE]   Message %d [%s]: %s\n", idx, msg.Role, contentPreview)
		}
		fmt.Printf("[DEBATE] ================================\n")

		// Notify Frontend: Start of Turn
		fmt.Printf("[DEBATE] Sending turn_start for %s (%s)\n", currentName, roleTag)
		sse.SendEvent("turn_start", map[string]string{
			"speaker": currentName,
			"side":    roleTag,
		})

		// Stream
		stream, errChan := currentClient.ChatStream(turnMessages)

		fullContent := ""

		// Read Stream
	StreamLoop:
		for {
			select {
			case content, ok := <-stream:
				if !ok {
					break StreamLoop
				}
				fullContent += content
				sse.SendEvent("chunk", map[string]string{
					"text": content,
					"side": roleTag,
				})
			case err := <-errChan:
				if err != nil {
					sse.SendEvent("error", map[string]string{"error": err.Error()})
					return
				}
			}
		}

		// Clean up the response before saving
		// Remove leading/trailing whitespace and any remaining special tokens
		cleanContent := strings.TrimSpace(fullContent)

		// Notify Frontend: End of Turn
		fmt.Printf("[DEBATE] Sending turn_end for %s (%s), content length: %d\n", currentName, roleTag, len(cleanContent))
		fmt.Printf("[DEBATE] Content preview: %s...\n", func() string {
			if len(cleanContent) > 80 {
				return cleanContent[:80]
			}
			return cleanContent
		}())
		sse.SendEvent("turn_end", map[string]string{
			"content": cleanContent,
			"side":    roleTag,
		})

		// Save this response to conversation history
		conversationHistory = append(conversationHistory, cleanContent)
		fmt.Printf("[DEBATE] History now has %d entries\n", len(conversationHistory))

		// Pause before next turn to allow frontend to settle and user to read
		time.Sleep(2 * time.Second)
	}

	sse.SendEvent("done", map[string]string{"status": "complete"})
}
