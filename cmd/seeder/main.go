package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/rizkyalamsyah_dev/library-golang/config"
	"github.com/rizkyalamsyah_dev/library-golang/internal/infrastructure/database"
	"github.com/rizkyalamsyah_dev/library-golang/internal/seeders"
)

func main() {
	// Parse command line flags
	var (
		seedAll    = flag.Bool("all", false, "Run all seeders")
		seedUser   = flag.Bool("user", false, "Run user seeder only")
		clearUsers = flag.Bool("clear-users", false, "Clear all users (dangerous!)")
		listFlag   = flag.Bool("list", false, "List all available seeders")
		helpFlag   = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	// Show help
	if *helpFlag {
		showHelp()
		return
	}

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

	// Initialize seeder manager
	seederManager := seeders.NewSeederManager()
	userSeeder := seeders.NewUserSeeder()

	// Register seeders
	seederManager.Register(userSeeder)

	// List seeders
	if *listFlag {
		fmt.Println("📋 Available seeders:")
		for _, name := range seederManager.GetSeeders() {
			fmt.Printf("   - %s\n", name)
		}
		return
	}

	// Clear users (dangerous operation)
	if *clearUsers {
		fmt.Print("⚠️  Are you sure you want to delete ALL users? This action cannot be undone! (y/N): ")
		var response string
		fmt.Scanln(&response)

		if response == "y" || response == "Y" || response == "yes" || response == "YES" {
			if err := userSeeder.ClearUsers(db); err != nil {
				log.Fatalf("Failed to clear users: %v", err)
			}
			fmt.Println("✅ Users cleared successfully")
		} else {
			fmt.Println("❌ Operation cancelled")
		}
		return
	}

	// Run specific seeder
	if *seedUser {
		if err := seederManager.Run(db, "UserSeeder"); err != nil {
			log.Fatalf("Failed to run user seeder: %v", err)
		}
		return
	}

	// Run all seeders
	if *seedAll {
		if err := seederManager.RunAll(db); err != nil {
			log.Fatalf("Failed to run seeders: %v", err)
		}
		return
	}

	// Default: show help if no flags provided
	if len(os.Args) == 1 {
		showHelp()
		return
	}

	fmt.Println("❌ Invalid combination of flags. Use -help to see available options.")
}

func showHelp() {
	fmt.Println("🌱 Database Seeder")
	fmt.Println("==================")
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("  go run cmd/seeder/main.go [options]")
	fmt.Println("")
	fmt.Println("Options:")
	fmt.Println("  -all              Run all seeders")
	fmt.Println("  -user             Run user seeder only")
	fmt.Println("  -clear-users      Clear all users (dangerous!)")
	fmt.Println("  -list             List all available seeders")
	fmt.Println("  -help             Show this help message")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("  go run cmd/seeder/main.go -all")
	fmt.Println("  go run cmd/seeder/main.go -user")
	fmt.Println("  go run cmd/seeder/main.go -list")
	fmt.Println("  go run cmd/seeder/main.go -clear-users")
	fmt.Println("")
	fmt.Println("Default users that will be created:")
	fmt.Println("  - admin@example.com (Admin)")
	fmt.Println("  - superadmin@example.com (Admin)")
	fmt.Println("  - john.doe@example.com (User)")
	fmt.Println("  - jane.smith@example.com (User)")
	fmt.Println("  - test@example.com (User)")
}
