package models

import (
	"strings"
	"time"
)

type Employee struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Position  string    `json:"position"`
	Salary    float64   `json:"salary"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type EmployeeRequest struct {
	Name     string  `json:"name"`
	Email    string  `json:"email"`
	Position string  `json:"position"`
	Salary   float64 `json:"salary"`
}

func (r *EmployeeRequest) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.TrimSpace(strings.ToLower(r.Email))
	r.Position = strings.TrimSpace(r.Position)
}

func (r EmployeeRequest) Validate() map[string]string {
	errors := make(map[string]string)

	if r.Name == "" {
		errors["name"] = "name is required"
	}

	if r.Email == "" {
		errors["email"] = "email is required"
	} else if !strings.Contains(r.Email, "@") {
		errors["email"] = "email must be valid"
	}

	if r.Position == "" {
		errors["position"] = "position is required"
	}

	if r.Salary < 0 {
		errors["salary"] = "salary must be greater than or equal to 0"
	}

	return errors
}
