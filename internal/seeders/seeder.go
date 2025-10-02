package seeders

import (
	"database/sql"
	"fmt"
)

// Seeder interface untuk semua seeder
type Seeder interface {
	Seed(db *sql.DB) error
	GetName() string
}

// SeederManager untuk mengelola semua seeder
type SeederManager struct {
	seeders []Seeder
}

// NewSeederManager membuat instance baru SeederManager
func NewSeederManager() *SeederManager {
	return &SeederManager{
		seeders: make([]Seeder, 0),
	}
}

// Register menambahkan seeder ke manager
func (sm *SeederManager) Register(seeder Seeder) {
	sm.seeders = append(sm.seeders, seeder)
}

// RunAll menjalankan semua seeder yang terdaftar
func (sm *SeederManager) RunAll(db *sql.DB) error {
	fmt.Println("🌱 Starting database seeding...")

	for _, seeder := range sm.seeders {
		fmt.Printf("📄 Running seeder: %s\n", seeder.GetName())
		if err := seeder.Seed(db); err != nil {
			return fmt.Errorf("error running seeder %s: %w", seeder.GetName(), err)
		}
		fmt.Printf("✅ Seeder %s completed successfully\n", seeder.GetName())
	}

	fmt.Println("🎉 All seeders completed successfully!")
	return nil
}

// Run menjalankan seeder tertentu berdasarkan nama
func (sm *SeederManager) Run(db *sql.DB, seederName string) error {
	for _, seeder := range sm.seeders {
		if seeder.GetName() == seederName {
			fmt.Printf("🌱 Running seeder: %s\n", seeder.GetName())
			if err := seeder.Seed(db); err != nil {
				return fmt.Errorf("error running seeder %s: %w", seeder.GetName(), err)
			}
			fmt.Printf("✅ Seeder %s completed successfully\n", seeder.GetName())
			return nil
		}
	}
	return fmt.Errorf("seeder %s not found", seederName)
}

// GetSeeders mendapatkan daftar semua seeder
func (sm *SeederManager) GetSeeders() []string {
	names := make([]string, len(sm.seeders))
	for i, seeder := range sm.seeders {
		names[i] = seeder.GetName()
	}
	return names
}
