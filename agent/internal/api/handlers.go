package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"pocketadmin/agent/internal/system"
	"time"
)


// Handlers holds dependencies for all HTTP handlers.
type Handlers struct {
	collector *system.Collector
}

// NewHandlers creates a new Handlers instance with the provided dependencies.
func NewHandlers(collector *system.Collector) *Handlers {
	return &Handlers{
		collector: collector,
	}
}

// CommandHandler receives a command from the client.
func (h *Handlers) CommandHandler(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writeJSON(responseWriter, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}
	// Decode the request body into a map[string]string (json map)
	var command map[string]string
	err := json.NewDecoder(request.Body).Decode(&command) // passes the pointer to the command map (to use it as a referance not a value)
	if command["command"] == "" {
		writeJSON(responseWriter, http.StatusBadRequest, map[string]string{
			"error": "command is required",
		})
		return
	}
	if err != nil {
		writeJSON(responseWriter, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}
	fmt.Println("Received command: ", command["command"])
	writeJSON(responseWriter, http.StatusOK, map[string]string{
		"response": "received command",
	})
}

// HealthHandler confirms the agent is alive.
func (h *Handlers) HealthHandler(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeJSON(responseWriter, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}
	writeJSON(responseWriter, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC(),
	})
}


// StatsHandler returns the current system stats from the collector.
func (h *Handlers) MetricsHandler(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeJSON(responseWriter, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}
	stats := h.collector.GetStats()
	writeJSON(responseWriter, http.StatusOK, map[string]any{
		"stats": stats,
	})
}

/*
Shared helper
*/

// writeJSON sends a JSON response with correct headers.
func writeJSON(responseWriter http.ResponseWriter, status int, payload any) {
	responseWriter.Header().Set("Content-Type", "application/json")
	responseWriter.WriteHeader(status)

	// Intentionally ignore encoding errors for Phase 1 simplicity
	_ = json.NewEncoder(responseWriter).Encode(payload)
}
