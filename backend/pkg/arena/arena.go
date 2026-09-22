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
	MaxSentences int    `json:"maxSentences"` // 0 = unlimited
}

// DebateRequest defines the payload to start a debate
type DebateRequest struct {
	Topic        string            `json:"topic"`
	Rounds       int               `json:"rounds"` // Optional limit
	ParticipantA ParticipantConfig `json:"participantA"`
	ParticipantB ParticipantConfig `json:"participantB"`
}

// HistoryEntry represents one message in the debate history
type HistoryEntry struct {
	Speaker string
	Side    string // "A" or "B"
	Content string
	Round   int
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
	})

	clientB := llm.NewClient(llm.Config{
		BaseURL: req.ParticipantB.BaseURL,
		APIKey:  req.ParticipantB.APIKey,
		Model:   req.ParticipantB.Model,
	})

	// Shared History with full metadata
	conversationHistory := []HistoryEntry{}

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
		var currentConfig ParticipantConfig
		var roleTag string // Just for ID in frontend

		if i%2 == 0 {
			currentClient = clientA
			currentName = req.ParticipantA.Name
			currentSystemPrompt = req.ParticipantA.SystemPrompt
			currentConfig = req.ParticipantA
			roleTag = "A"
		} else {
			currentClient = clientB
			currentName = req.ParticipantB.Name
			currentSystemPrompt = req.ParticipantB.SystemPrompt
			currentConfig = req.ParticipantB
			roleTag = "B"
		}

		fmt.Printf("[DEBATE] Round %d: %s (%s) is speaking\n", i, currentName, roleTag)

		// Construct Messages for this turn
		// System prompt includes both the debate topic and the speaker's persona
		systemPrompt := fmt.Sprintf("The topic of the debate is: %s\n\n%s", req.Topic, currentSystemPrompt)

		// Add sentence limit instruction if specified
		if currentConfig.MaxSentences > 0 {
			systemPrompt += fmt.Sprintf("\n\nIMPORTANT: You must respond in exactly %d sentence%s. Be concise and start generating immediately.",
				currentConfig.MaxSentences,
				func() string {
					if currentConfig.MaxSentences == 1 {
						return ""
					}
					return "s"
				}())
		}

		turnMessages := []llm.Message{
			{Role: "system", Content: systemPrompt},
		}

		// Build conversation context from FULL history
		if len(conversationHistory) == 0 {
			// First turn: give opening instruction
			turnMessages = append(turnMessages, llm.Message{
				Role:    "user",
				Content: "Please begin the debate with your opening statement.",
			})
			fmt.Printf("[DEBATE] First turn - no history\n")
		} else {
			// Build context with proper role alternation, but manage length for free tier limits
			// For the current speaker: their own messages are "assistant", opponent's are "user"
			fmt.Printf("[DEBATE] Building context with %d history entries for %s\n", len(conversationHistory), currentName)

			// For free tier models, limit context to prevent 400 errors
			maxHistoryEntries := 10 // Keep last 5 exchanges (10 messages)
			if strings.Contains(strings.ToLower(currentConfig.Model), "free") {
				maxHistoryEntries = 4 // Keep last 2 exchanges for free tier
				fmt.Printf("[DEBATE] Free tier model detected, limiting history to %d entries\n", maxHistoryEntries)
			}

			// Take only the most recent entries
			recentHistory := conversationHistory
			if len(conversationHistory) > maxHistoryEntries {
				recentHistory = conversationHistory[len(conversationHistory)-maxHistoryEntries:]
				fmt.Printf("[DEBATE] Truncated history from %d to %d entries\n", len(conversationHistory), len(recentHistory))
			}

			for idx, entry := range recentHistory {
				// Skip empty entries to prevent conversation corruption
				if len(strings.TrimSpace(entry.Content)) == 0 {
					fmt.Printf("[DEBATE]   Skipping empty history entry [%d] Round %d: %s (%s)\n",
						idx, entry.Round, entry.Speaker, entry.Side)
					continue
				}

				var role string
				if entry.Side == roleTag {
					// This is the current speaker's own previous message
					role = "assistant"
				} else {
					// This is the opponent's message
					role = "user"
				}

				turnMessages = append(turnMessages, llm.Message{
					Role:    role,
					Content: entry.Content,
				})

				fmt.Printf("[DEBATE]   History[%d] Round %d: %s (%s) -> role=%s, length=%d\n",
					idx, entry.Round, entry.Speaker, entry.Side, role, len(entry.Content))
			}

			fmt.Printf("[DEBATE] Total messages in context: %d (including system prompt)\n", len(turnMessages))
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

		// Calculate max_tokens based on sentence limit
		// Estimate: ~50 tokens per sentence (conservative average)
		maxTokens := 0
		if currentConfig.MaxSentences > 0 {
			// Check if this is a reasoning model and add extra budget for reasoning overhead
			reasoningOverhead := 0
			if strings.Contains(strings.ToLower(currentConfig.Model), "thinking") ||
				strings.Contains(strings.ToLower(currentConfig.Model), "reasoning") ||
				strings.Contains(strings.ToLower(currentConfig.Model), "k2") {
				// Reasoning models can consume 15,000+ tokens just for reasoning
				// Add substantial overhead to ensure actual response generation
				reasoningOverhead = 20000 // Large buffer for reasoning process
				fmt.Printf("[DEBATE] Reasoning model detected: %s, adding %d token overhead\n", currentConfig.Model, reasoningOverhead)
			}

			maxTokens = currentConfig.MaxSentences*400 + reasoningOverhead
			fmt.Printf("[DEBATE] Max sentences: %d, calculated max_tokens: %d (includes %d reasoning overhead)\n",
				currentConfig.MaxSentences, maxTokens, reasoningOverhead)
		}

		// Stream
		fmt.Printf("[DEBATE] Starting stream for %s (%s) with max_tokens=%d\n", currentName, roleTag, maxTokens)
		fmt.Printf("[DEBATE] Messages being sent to %s (%s):\n", currentName, roleTag)
		for i, msg := range turnMessages {
			fmt.Printf("[DEBATE]   Msg[%d] [%s]: %s\n", i, msg.Role, msg.Content[:min(len(msg.Content), 100)])
		}
		stream, errChan := currentClient.ChatStream(turnMessages, maxTokens)
		fmt.Printf("[DEBATE] ChatStream returned for %s (%s)\n", currentName, roleTag)

		fullContent := ""
		chunkCount := 0

		// Read Stream
	StreamLoop:
		for {
			select {
			case content, ok := <-stream:
				if !ok {
					fmt.Printf("[DEBATE] Stream closed for %s (%s) after %d chunks, total content length: %d\n",
						currentName, roleTag, chunkCount, len(fullContent))
					break StreamLoop
				}
				fullContent += content
				chunkCount++
				if chunkCount <= 3 || chunkCount%10 == 0 {
					fmt.Printf("[DEBATE] %s (%s) chunk %d: '%s' (total length: %d)\n",
						currentName, roleTag, chunkCount, content[:min(len(content), 50)], len(fullContent))
				}
				sse.SendEvent("chunk", map[string]string{
					"text": content,
					"side": roleTag,
				})
			case err := <-errChan:
				if err != nil {
					fmt.Printf("[DEBATE] Stream error for %s (%s): %v\n", currentName, roleTag, err)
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

		// Only save to conversation history if the response is not empty
		// This prevents corrupted conversation context when sentence limits result in empty responses
		if len(cleanContent) > 0 {
			// Save this response to conversation history with full metadata
			conversationHistory = append(conversationHistory, HistoryEntry{
				Speaker: currentName,
				Side:    roleTag,
				Content: cleanContent,
				Round:   i,
			})
			fmt.Printf("[DEBATE] History now has %d entries (Round %d: %s)\n", len(conversationHistory), i, currentName)
		} else {
			fmt.Printf("[DEBATE] Skipping empty response from %s (%s) - not adding to history\n", currentName, roleTag)
		}

		// Pause before next turn to allow frontend to settle and user to read
		// Also helps with API provider rate limiting
		time.Sleep(3 * time.Second)
	}

	sse.SendEvent("done", map[string]string{"status": "complete"})
}
