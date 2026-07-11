package handlers

import (
	"encoding/json"
	"net/http"
)

type HealthResponse struct{
	Status string `json:"status"`
	Message string `json:"message"`
}

func HealthHandler(w http.ResponseWriter,r *http.Request){
	
	response:=HealthResponse{
		Status:"Success",
		Message: "server is running",
	}

	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(response)
}