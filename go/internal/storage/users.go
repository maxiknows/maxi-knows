package storage

import (
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserExists   = errors.New("username or email already exists")
)

type User struct {
	ID                 int
	Username           string
	PasswordHash       string
	MustChangePassword bool
}

// GetUserByUsername returns ErrUserNotFound if no such user exists.
func GetUserByUsername(db *sql.DB, username string) (User, error) {
	var u User
	err := db.QueryRow(
		"SELECT id, username, password, must_change_password FROM users WHERE username = $1",
		username,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.MustChangePassword)

	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	return u, err
}

// UserExists reports whether the username or the email is already taken.
func UserExists(db *sql.DB, username, email string) (bool, error) {
	var id int
	err := db.QueryRow(
		"SELECT id FROM users WHERE username = $1 OR email = $2",
		username, email,
	).Scan(&id)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// CreateUser inserts a user. If the table has UNIQUE constraints on
// username/email, a violation is reported as ErrUserExists.
func CreateUser(db *sql.DB, username, email, passwordHash string) error {
	_, err := db.Exec(
		"INSERT INTO users (username, email, password) VALUES ($1, $2, $3)",
		username, email, passwordHash,
	)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrUserExists
	}

	return err
}

func UpdatePassword(db *sql.DB, userID int, passwordHash string) error {
	_, err := db.Exec(
		"UPDATE users SET password = $1 WHERE id = $2",
		passwordHash, userID,
	)
	return err
}

// CountUsers returns the total number of registered users.
func CountUsers(db *sql.DB) (int, error) {
	var count int

	err := db.QueryRow(
		"SELECT COUNT(*) FROM users",
	).Scan(&count)

	return count, err
}
