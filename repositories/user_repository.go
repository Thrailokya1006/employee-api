package repositories

import (
	"database/sql"
	"errors"

	"employee-api/models"
)

var ErrUserAlreadyExists = errors.New("user already exists")

type UserRepository interface {
	GetByUsername(username string) (models.User, error)
	Create(username, passwordHash, role string) error
	Count() (int, error)
}

type SQLiteUserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &SQLiteUserRepository{db: db}
}

func (r *SQLiteUserRepository) GetByUsername(username string) (models.User, error) {
	var user models.User
	err := r.db.QueryRow(
		`SELECT id, username, password_hash, role FROM users WHERE username = ?`,
		username,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Role)

	return user, err
}

func (r *SQLiteUserRepository) Create(username, passwordHash, role string) error {
	_, err := r.db.Exec(
		`INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?)`,
		username,
		passwordHash,
		role,
	)
	if err != nil {
		if isUniqueConstraintError(err) {
			return ErrUserAlreadyExists
		}

		return err
	}

	return nil
}

func (r *SQLiteUserRepository) Count() (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count)
	return count, err
}
