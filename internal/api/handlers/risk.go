package handlers

import (
	"encoding/json"
	"net/http"

	db "risk/internal/storage" 
)

// GetRiskScores handles GET requests to fetch all asset risk scores.
func GetRiskScores(w http.ResponseWriter, r *http.Request) {
	scores, err := db.GetAllRiskScores()
	if err != nil {
		http.Error(w, "Failed to fetch risk scores", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(scores)
}

