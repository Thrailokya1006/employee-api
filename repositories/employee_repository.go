package repositories

import (
	"database/sql"

	"employee-api/models"
)

type EmployeeRepository interface {
	Create(input models.EmployeeRequest) (models.Employee, error)
	List() ([]models.Employee, error)
	GetByID(id int64) (models.Employee, error)
	Update(id int64, input models.EmployeeRequest) (models.Employee, error)
	Delete(id int64) error
}

type SQLiteEmployeeRepository struct {
	db *sql.DB
}

func NewEmployeeRepository(db *sql.DB) EmployeeRepository {
	return &SQLiteEmployeeRepository{db: db}
}

func (r *SQLiteEmployeeRepository) Create(input models.EmployeeRequest) (models.Employee, error) {
	result, err := r.db.Exec(
		`INSERT INTO employees (name, email, position, salary) VALUES (?, ?, ?, ?)`,
		input.Name,
		input.Email,
		input.Position,
		input.Salary,
	)
	if err != nil {
		return models.Employee{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Employee{}, err
	}

	return r.GetByID(id)
}

func (r *SQLiteEmployeeRepository) List() ([]models.Employee, error) {
	rows, err := r.db.Query(
		`SELECT id, name, email, position, salary, created_at, updated_at FROM employees ORDER BY id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	employees := make([]models.Employee, 0)
	for rows.Next() {
		employee, err := scanEmployee(rows)
		if err != nil {
			return nil, err
		}

		employees = append(employees, employee)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return employees, nil
}

func (r *SQLiteEmployeeRepository) GetByID(id int64) (models.Employee, error) {
	row := r.db.QueryRow(
		`SELECT id, name, email, position, salary, created_at, updated_at FROM employees WHERE id = ?`,
		id,
	)

	return scanEmployee(row)
}

func (r *SQLiteEmployeeRepository) Update(id int64, input models.EmployeeRequest) (models.Employee, error) {
	result, err := r.db.Exec(
		`UPDATE employees SET name = ?, email = ?, position = ?, salary = ? WHERE id = ?`,
		input.Name,
		input.Email,
		input.Position,
		input.Salary,
		id,
	)
	if err != nil {
		return models.Employee{}, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return models.Employee{}, err
	}

	if rowsAffected == 0 {
		return models.Employee{}, sql.ErrNoRows
	}

	return r.GetByID(id)
}

func (r *SQLiteEmployeeRepository) Delete(id int64) error {
	result, err := r.db.Exec(`DELETE FROM employees WHERE id = ?`, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

type employeeScanner interface {
	Scan(dest ...any) error
}

func scanEmployee(scanner employeeScanner) (models.Employee, error) {
	var employee models.Employee
	err := scanner.Scan(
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
