package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jobqueue/internals/models"
	"github.com/jobqueue/internals/repository"
)

type JobRequest struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type Job struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
	Status  string          `json:"status"`
}

type JobResponse struct {
	Message string `json:"message"`
	ID      string `json:"id"`
}

type ResizeImagePayload struct {
	URL   string `json:"url"`
	Width int    `json:"width"`
}

type SendEmailPayload struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type ScrapeURLPayload struct {
	URL string `json:"url"`
}

var jobs = make(map[string]Job)

func CreateJob(w http.ResponseWriter, r *http.Request) {

	var req JobRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	switch req.Type {

	case "resize_image":
		var payload ResizeImagePayload
		if err := json.Unmarshal(req.Payload, &payload) 
		err != nil {
			http.Error(w, "Invalid resize_image payload", http.StatusBadRequest)
			return
		}

	case "send_email":
		var payload SendEmailPayload
		if err := json.Unmarshal(req.Payload, &payload)
		 err != nil {
			http.Error(w, "Invalid send_email payload", http.StatusBadRequest)
			return
		}

	case "scrape_url":
		var payload ScrapeURLPayload
		if err := json.Unmarshal(req.Payload, &payload)
		err != nil {
			http.Error(w, "Invalid scrape_url payload", http.StatusBadRequest)
			return
		}

	default:
		http.Error(w, "Unknown job type", http.StatusBadRequest)
		return
	}


	job := models.Job{
		ID: uuid.New().String(),
		Type: req.Type,
		Payload: req.Payload,
		Status: "pending",
	}


	err := repository.CreateJob(job)
	if err != nil {
		http.Error(w, "Unable to save job", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(job)
}

func GetJobByUid(w http.ResponseWriter, r *http.Request){
	uid:=chi.URLParam(r,"uid")

	job, err := repository.GetJobByID(uid)
	if err != nil {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}


		w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(job)


}