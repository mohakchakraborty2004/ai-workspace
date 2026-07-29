package handlers

import (
	"encoding/json"
	"net/http"
)

type HealthHandler struct{}

type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {

	response := HealthResponse{
		Status:  "success",
		Message: "Workspace Cloud is healthy",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(response)
}