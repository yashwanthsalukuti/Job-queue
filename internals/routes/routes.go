package routes

import (
	"github.com/jobqueue/internals/handlers"

	"github.com/go-chi/chi/v5"
)

func RegisterRoutes() *chi.Mux{

	r := chi.NewRouter()

	r.Get("/health",handlers.HealthHandler)
	r.Post("/createJob",handlers.CreateJob)
	r.Get("/job/{uid}",handlers.GetJobByUid)
	
	return r
}