package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"llm-arena/pkg/arena"
	"llm-arena/pkg/security"
)

// ConfigEntry wraps the request with a timestamp for cleanup
type ConfigEntry struct {
	Data      arena.DebateRequest
	CreatedAt time.Time
}

var (
	configStore = make(map[string]ConfigEntry)
	storeMutex  sync.RWMutex
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/config/", handleConfig)
	mux.HandleFunc("/api/stream/", handleStream)

	// Start cleanup routine for memory safety
	go cleanupStore()

	// Use security middleware with proper CORS for Angular dev server
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      security.CORSMiddleware("http://localhost:4200", mux), // Allow Angular Dev Server
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 0, // Must be 0 for SSE to work
		IdleTimeout:  60 * time.Second,
	}

	fmt.Println("Secure Server starting on :8080")
	log.Fatal(srv.ListenAndServe())
}

func cleanupStore() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		storeMutex.Lock()
		for k, v := range configStore {
			if time.Since(v.CreatedAt) > 10*time.Minute {
				delete(configStore, k)
			}
		}
		storeMutex.Unlock()
	}
}

func handleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract ID from URL /api/config/{id}
	id := r.URL.Path[len("/api/config/"):]
	if id == "" {
		writeError(w, "Missing ID", http.StatusBadRequest)
		return
	}

	var req arena.DebateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	storeMutex.Lock()
	configStore[id] = ConfigEntry{
		Data:      req,
		CreatedAt: time.Now(),
	}
	storeMutex.Unlock()

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "stored", "id": id})
}

func handleStream(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL /api/stream/{id}
	id := r.URL.Path[len("/api/stream/"):]
	if id == "" {
		writeError(w, "Missing ID", http.StatusBadRequest)
		return
	}

	storeMutex.RLock()
	config, exists := configStore[id]
	storeMutex.RUnlock()

	if !exists {
		writeError(w, "Session not found", http.StatusNotFound)
		return
	}

	// Clean up store to prevent memory leak (optional, or use a TTL cache)
	// storeMutex.Lock()
	// delete(configStore, id)
	// storeMutex.Unlock()

	sse, err := arena.NewSSEServer(w)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	arena.RunDebate(config.Data, sse)
}

func writeError(w http.ResponseWriter, message string, code int) {
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
