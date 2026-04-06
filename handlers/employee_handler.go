package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"employee-api/database"
	"employee-api/models"
)

type errorResponse struct {
	Error   string            `json:"error"`
	Details map[string]string `json:"details,omitempty"`
}

func CreateEmployee(w http.ResponseWriter, r *http.Request) {
	var input models.EmployeeRequest
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	input.Normalize()
	if validationErrors := input.Validate(); len(validationErrors) > 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error:   "validation failed",
			Details: validationErrors,
		})
		return
	}

	result, err := database.DB.Exec(
		`INSERT INTO employees (name, email, position, salary) VALUES (?, ?, ?, ?)`,
		input.Name,
		input.Email,
		input.Position,
		input.Salary,
	)
	if err != nil {
		handleDatabaseError(w, err)
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to fetch created employee id"})
		return
	}

	employee, err := getEmployeeByID(id)
	if err != nil {
		handleLookupError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, employee)
}

func ListEmployees(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(
		`SELECT id, name, email, position, salary, created_at, updated_at FROM employees ORDER BY id ASC`,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to fetch employees"})
		return
	}
	defer rows.Close()

	employees := make([]models.Employee, 0)
	for rows.Next() {
		var employee models.Employee
		if err := rows.Scan(
			&employee.ID,
			&employee.Name,
			&employee.Email,
			&employee.Position,
			&employee.Salary,
			&employee.CreatedAt,
			&employee.UpdatedAt,
		); err != nil {
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to parse employees"})
			return
		}

		employees = append(employees, employee)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed while reading employees"})
		return
	}

	writeJSON(w, http.StatusOK, employees)
}

func GetEmployee(w http.ResponseWriter, r *http.Request) {
	id, err := employeeIDFromRequest(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	employee, err := getEmployeeByID(id)
	if err != nil {
		handleLookupError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, employee)
}

func UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	id, err := employeeIDFromRequest(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	var input models.EmployeeRequest
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	input.Normalize()
	if validationErrors := input.Validate(); len(validationErrors) > 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error:   "validation failed",
			Details: validationErrors,
		})
		return
	}

	result, err := database.DB.Exec(
		`UPDATE employees SET name = ?, email = ?, position = ?, salary = ? WHERE id = ?`,
		input.Name,
		input.Email,
		input.Position,
		input.Salary,
		id,
	)
	if err != nil {
		handleDatabaseError(w, err)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to verify updated employee"})
		return
	}

	if rowsAffected == 0 {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "employee not found"})
		return
	}

	employee, err := getEmployeeByID(id)
	if err != nil {
		handleLookupError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, employee)
}

func DeleteEmployee(w http.ResponseWriter, r *http.Request) {
	id, err := employeeIDFromRequest(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	result, err := database.DB.Exec(`DELETE FROM employees WHERE id = ?`, id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to delete employee"})
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to verify deleted employee"})
		return
	}

	if rowsAffected == 0 {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "employee not found"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func getEmployeeByID(id int64) (models.Employee, error) {
	var employee models.Employee
	err := database.DB.QueryRow(
		`SELECT id, name, email, position, salary, created_at, updated_at FROM employees WHERE id = ?`,
		id,
	).Scan(
		&employee.ID,
		&employee.Name,
		&employee.Email,
		&employee.Position,
		&employee.Salary,
		&employee.CreatedAt,
		&employee.UpdatedAt,
	)

	return employee, err
}

func employeeIDFromRequest(r *http.Request) (int64, error) {
	rawID := strings.TrimSpace(r.PathValue("id"))
	if rawID == "" {
		return 0, errors.New("employee id is required")
	}

	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("employee id must be a positive integer")
	}

	return id, nil
}

func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		return errors.New("request body must be valid JSON")
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}

func handleLookupError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "employee not found"})
		return
	}

	writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to fetch employee"})
}

func handleDatabaseError(w http.ResponseWriter, err error) {
	if strings.Contains(strings.ToLower(err.Error()), "unique") {
		writeJSON(w, http.StatusConflict, errorResponse{Error: "employee email already exists"})
		return
	}

	writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "database operation failed"})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if payload == nil {
		return
	}

	_ = json.NewEncoder(w).Encode(payload)
}
