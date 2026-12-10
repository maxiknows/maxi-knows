package storage

import (
	"database/sql"
	"errors"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Connect to a separate PostgreSQL database for testing.
func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("TEST_DATABASE_URL is not set")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	// Ensure that tests only use the dedicated test database.
	var databaseName string
	if err := db.QueryRow("SELECT current_database()").Scan(&databaseName); err != nil {
		t.Fatal(err)
	}

	if databaseName != "maxiknows_test" {
		t.Fatal("Tests must use the maxiknows_test database")
	}

	// Reset test data before each test.
	_, err = db.Exec("TRUNCATE TABLE sessions, users RESTART IDENTITY")
	if err != nil {
		t.Fatal(err)
	}

	return db
}

func TestCreateAndGetUser(t *testing.T) {
	db := setupTestDB(t)

	// Create a user
	err := CreateUser(db, "testuser", "test@example.com", "hashedpassword")
	if err != nil {
		t.Fatalf("Could not create user: %v", err)
	}

	// Retrieve the user
	user, err := GetUserByUsername(db, "testuser")
	if err != nil {
		t.Fatalf("Could not retrieve user: %v", err)
	}

	// Verify the stored data
	if user.Username != "testuser" {
		t.Errorf("Expected username testuser, got %s", user.Username)
	}

	if user.PasswordHash != "hashedpassword" {
		t.Errorf("Expected password hash hashedpassword, got %s", user.PasswordHash)
	}
}

func TestCreateDuplicateUser(t *testing.T) {
	db := setupTestDB(t)

	// Create the first user
	err := CreateUser(db, "testuser", "test@example.com", "hashedpassword")
	if err != nil {
		t.Fatalf("Could not create first user: %v", err)
	}

	// Try to create a user with the same username
	err = CreateUser(db, "testuser", "another@example.com", "hashedpassword")

	// A duplicate username should return an error
	if !errors.Is(err, ErrUserExists) {
		t.Errorf("Expected ErrUserExists, got %v", err)
	}
}

func TestCreateDuplicateEmail(t *testing.T) {
	db := setupTestDB(t)

	// Create the first user
	err := CreateUser(db, "testuser1", "test@example.com", "hashedpassword")
	if err != nil {
		t.Fatalf("Could not create first user: %v", err)
	}

	// Try to create another user with the same email
	err = CreateUser(db, "testuser2", "test@example.com", "hashedpassword")

	// A duplicate email should return an error
	if !errors.Is(err, ErrUserExists) {
		t.Errorf("Expected ErrUserExists, got %v", err)
	}
}

func TestGetUserNotFound(t *testing.T) {
	db := setupTestDB(t)

	// Try to retrieve a user that does not exist
	_, err := GetUserByUsername(db, "nonexistent")

	// Expect ErrUserNotFound
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}
}
