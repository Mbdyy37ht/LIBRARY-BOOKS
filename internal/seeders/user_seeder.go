package seeders

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// UserSeeder untuk seeding data user
type UserSeeder struct{}

// NewUserSeeder membuat instance baru UserSeeder
func NewUserSeeder() *UserSeeder {
	return &UserSeeder{}
}

// GetName mengembalikan nama seeder
func (us *UserSeeder) GetName() string {
	return "UserSeeder"
}

// Seed menjalankan seeding data user
func (us *UserSeeder) Seed(db *sql.DB) error {
	ctx := context.Background()

	// Data users yang akan di-seed
	users := []struct {
		name     string
		email    string
		password string
		role     string
	}{
		{
			name:     "Admin User",
			email:    "admin@example.com",
			password: "admin123",
			role:     "admin",
		},
		{
			name:     "John Doe",
			email:    "john.doe@example.com",
			password: "user123",
			role:     "user",
		},
		{
			name:     "Jane Smith",
			email:    "jane.smith@example.com",
			password: "user123",
			role:     "user",
		},
		{
			name:     "Super Admin",
			email:    "superadmin@example.com",
			password: "superadmin123",
			role:     "admin",
		},
		{
			name:     "Test User",
			email:    "test@example.com",
			password: "test123",
			role:     "user",
		},
	}

	for _, userData := range users {
		// Check if user already exists
		var existingID int64
		err := db.QueryRowContext(ctx, "SELECT id FROM users WHERE email = ?", userData.email).Scan(&existingID)

		if err == nil {
			fmt.Printf("⚠️  User with email %s already exists, skipping...\n", userData.email)
			continue
		} else if err != sql.ErrNoRows {
			return fmt.Errorf("error checking existing user %s: %w", userData.email, err)
		}

		// Hash password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(userData.password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("error hashing password for %s: %w", userData.email, err)
		}

		// Insert user
		query := `INSERT INTO users (name, email, password, role, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`
		now := time.Now()

		result, err := db.ExecContext(ctx, query, userData.name, userData.email, string(hashedPassword), userData.role, now, now)
		if err != nil {
			return fmt.Errorf("error inserting user %s: %w", userData.email, err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("error getting last insert id for %s: %w", userData.email, err)
		}

		fmt.Printf("✨ Created %s user: %s (ID: %d)\n", userData.role, userData.email, id)
	}

	return nil
}

// SeedSingleUser untuk seeding user tunggal
func (us *UserSeeder) SeedSingleUser(db *sql.DB, name, email, password, role string) error {
	ctx := context.Background()

	// Check if user already exists
	var existingID int64
	err := db.QueryRowContext(ctx, "SELECT id FROM users WHERE email = ?", email).Scan(&existingID)

	if err == nil {
		return fmt.Errorf("user with email %s already exists", email)
	} else if err != sql.ErrNoRows {
		return fmt.Errorf("error checking existing user %s: %w", email, err)
	}

	// Validate role
	if role != "user" && role != "admin" {
		return fmt.Errorf("invalid role: %s. Must be 'user' or 'admin'", role)
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("error hashing password: %w", err)
	}

	// Insert user
	query := `INSERT INTO users (name, email, password, role, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`
	now := time.Now()

	result, err := db.ExecContext(ctx, query, name, email, string(hashedPassword), role, now, now)
	if err != nil {
		return fmt.Errorf("error inserting user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("error getting last insert id: %w", err)
	}

	fmt.Printf("✨ Created %s user: %s (ID: %d)\n", role, email, id)
	return nil
}

// ClearUsers untuk menghapus semua data user (hati-hati!)
func (us *UserSeeder) ClearUsers(db *sql.DB) error {
	ctx := context.Background()

	_, err := db.ExecContext(ctx, "DELETE FROM users")
	if err != nil {
		return fmt.Errorf("error clearing users table: %w", err)
	}

	// Reset auto increment
	_, err = db.ExecContext(ctx, "ALTER TABLE users AUTO_INCREMENT = 1")
	if err != nil {
		return fmt.Errorf("error resetting auto increment: %w", err)
	}

	fmt.Println("🗑️  All users deleted and auto increment reset")
	return nil
}
