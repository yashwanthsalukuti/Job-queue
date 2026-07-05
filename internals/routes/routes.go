package routes

import (
	"net/http"

	"github.com/jobqueue/internals/handlers"
)

func RegisterRoutes(){
	http.HandleFunc("/health",handlers.HealthHandler)
}