package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"employee-api/database"
	"employee-api/routes"
)

func main() {
	database.ConnectDB()
	database.SeedDefaultUsers()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: routes.Register(),
	}

	fmt.Printf("Server running on port %s\n", port)
	log.Fatal(server.ListenAndServe())
}
