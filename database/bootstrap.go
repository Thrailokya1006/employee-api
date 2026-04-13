package database

import (
	"log"

	"employee-api/auth"
	"employee-api/models"
	"employee-api/repositories"
)

func SeedDefaultUsers() {
	userRepository := repositories.NewUserRepository(DB)

	count, err := userRepository.Count()
	if err != nil {
		log.Fatalf("count users: %v", err)
	}

	if count > 0 {
		return
	}

	seedUser(userRepository, "admin", "admin123", models.RoleAdmin)
	seedUser(userRepository, "viewer", "viewer123", models.RoleViewer)
}

func seedUser(userRepository repositories.UserRepository, username, password, role string) {
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		log.Fatalf("hash password for %s: %v", username, err)
	}

	if err := userRepository.Create(username, passwordHash, role); err != nil {
		log.Fatalf("seed user %s: %v", username, err)
	}
}
