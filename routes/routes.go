package routes

import (
	"net/http"
	"os"
	"time"

	"employee-api/database"
	"employee-api/handlers"
	"employee-api/middleware"
	"employee-api/models"
	"employee-api/repositories"
)

func Register() http.Handler {
	mux := http.NewServeMux()
	employeeRepository := repositories.NewEmployeeRepository(database.DB)
	userRepository := repositories.NewUserRepository(database.DB)
	employeeHandler := handlers.NewEmployeeHandler(employeeRepository)
	authHandler := handlers.NewAuthHandler(userRepository, jwtSecret(), 24*time.Hour)
	authRequired := middleware.Authenticate(jwtSecret())
	adminOnly := middleware.RequireRoles(models.RoleAdmin)

	mux.HandleFunc("POST /login", authHandler.Login)
	mux.Handle("GET /employees", authRequired(http.HandlerFunc(employeeHandler.ListEmployees)))
	mux.Handle("GET /employees/{id}", authRequired(http.HandlerFunc(employeeHandler.GetEmployee)))
	mux.Handle("POST /employees", authRequired(adminOnly(http.HandlerFunc(employeeHandler.CreateEmployee))))
	mux.Handle("PUT /employees/{id}", authRequired(adminOnly(http.HandlerFunc(employeeHandler.UpdateEmployee))))
	mux.Handle("DELETE /employees/{id}", authRequired(adminOnly(http.HandlerFunc(employeeHandler.DeleteEmployee))))

	return mux
}

func jwtSecret() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "change-this-secret-in-production"
	}

	return secret
}
