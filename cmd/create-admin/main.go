package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/rizkyalamsyah_dev/library-golang/config"
	"github.com/rizkyalamsyah_dev/library-golang/internal/infrastructure/database"
	"github.com/rizkyalamsyah_dev/library-golang/internal/seeders"
)

func main() {
	fmt.Println("👑 Create Admin User")
	fmt.Println("===================")
	fmt.Println()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := database.NewMySQL(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	reader := bufio.NewReader(os.Stdin)

	// Get admin details
	fmt.Print("Enter admin name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	if name == "" {
		log.Fatal("Name cannot be empty")
	}

	fmt.Print("Enter admin email: ")
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)

	if email == "" {
		log.Fatal("Email cannot be empty")
	}

	// Get password
	fmt.Print("Enter admin password: ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	if len(password) < 6 {
		log.Fatal("Password must be at least 6 characters long")
	}

	// Confirm password
	fmt.Print("Confirm admin password: ")
	confirmPassword, _ := reader.ReadString('\n')
	confirmPassword = strings.TrimSpace(confirmPassword)

	if password != confirmPassword {
		log.Fatal("Passwords do not match")
	}

	// Create admin using seeder
	userSeeder := seeders.NewUserSeeder()

	fmt.Println()
	fmt.Printf("Creating admin user: %s (%s)\n", name, email)

	if err := userSeeder.SeedSingleUser(db, name, email, password, "admin"); err != nil {
		log.Fatalf("Failed to create admin user: %v", err)
	}

	fmt.Println("🎉 Admin user created successfully!")
	fmt.Println()
	fmt.Println("You can now login with:")
	fmt.Printf("  Email: %s\n", email)
	fmt.Printf("  Role: admin\n")
}
