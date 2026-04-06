package routes

import (
	"net/http"

	"employee-api/handlers"
)

func Register() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /employees", handlers.ListEmployees)
	mux.HandleFunc("POST /employees", handlers.CreateEmployee)
	mux.HandleFunc("GET /employees/{id}", handlers.GetEmployee)
	mux.HandleFunc("PUT /employees/{id}", handlers.UpdateEmployee)
	mux.HandleFunc("DELETE /employees/{id}", handlers.DeleteEmployee)

	return mux
}
