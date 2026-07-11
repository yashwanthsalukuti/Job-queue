package main

import (
	"log"
	"net/http"

	"github.com/jobqueue/internals/routes"
)


func main(){

	router := routes.RegisterRoutes()

	log.Println("Server running on :8080")

	log.Fatal(http.ListenAndServe(":8080", router))
}