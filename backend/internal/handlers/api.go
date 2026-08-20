package handlers

import (
	"encoding/json"
	"net/http"

	"certchain-doctor/internal/certs"
	"certchain-doctor/internal/diagnostics"
)

func Health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func Generate(w http.ResponseWriter, _ *http.Request) {
	bundle, err := certs.GenerateBundle()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bundle)
}

func Diagnose(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		FailureType string `json:"failureType"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ft := diagnostics.FailureType(payload.FailureType)
	response := diagnostics.DetailedDiagnosis(ft)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
