package main

import (
	"fmt"
	"net/http"

	"github.com/jobqueue/internals/routes"
)


func main(){
	
	routes.RegisterRoutes()

	fmt.Println("server is running on port 8080")

	err:=http.ListenAndServe(":8080",nil)

	if err!=nil {
        fmt.Println(err,"error")
	}
}