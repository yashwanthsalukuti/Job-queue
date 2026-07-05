package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type HealthResponse struct{
	Status string `json:"status"`
	Message string `json:"message"`
}

func healthHandler(w http.ResponseWriter,r *http.Request){
	
	response:=HealthResponse{
		Status:"Success",
		Message: "server is running",
	}

	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(response)
}

func main(){
	
	http.HandleFunc("/health",healthHandler)

	fmt.Println("server is running on port 8080")

	err:=http.ListenAndServe(":8080",nil)

	if err!=nil {
        fmt.Println(err,"error")
	}
}