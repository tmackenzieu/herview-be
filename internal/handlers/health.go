package handlers

import (
	"encoding/json"
	"net/http"
)

// Health responds with a simple OK payload. Useful for uptime checks
// and confirming Railway/Fly.io deploys are healthy.
func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}
