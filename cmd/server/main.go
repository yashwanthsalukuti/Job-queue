package main

import (
	"log"
	"net/http"

	"github.com/jobqueue/internals/db"
	"github.com/jobqueue/internals/routes"
)


func main(){
	db.ConnectDB()
	router := routes.RegisterRoutes()

	log.Println("Server running on :8080")

	log.Fatal(http.ListenAndServe(":8080", router))
}