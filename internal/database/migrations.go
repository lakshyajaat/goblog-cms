package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func (db *DB) RunMigrations(migrationsDir string) error {
	log.Println("Running database migrations...")

	// Read migration file
	migrationFile := filepath.Join(migrationsDir, "001_initial.sql")
	content, err := os.ReadFile(migrationFile)
	if err != nil {
		return fmt.Errorf("failed to read migration file: %w", err)
	}

	// Execute migration
	ctx := context.Background()
	if _, err := db.Pool.Exec(ctx, string(content)); err != nil {
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

func (db *DB) LoadSampleData(migrationsDir string) error {
	log.Println("Loading sample data...")

	sampleDataFile := filepath.Join(migrationsDir, "sample_data.sql")
	content, err := os.ReadFile(sampleDataFile)
	if err != nil {
		return fmt.Errorf("failed to read sample data file: %w", err)
	}

	ctx := context.Background()
	if _, err := db.Pool.Exec(ctx, string(content)); err != nil {
		return fmt.Errorf("failed to load sample data: %w", err)
	}

	log.Println("Sample data loaded successfully")
	return nil
}
