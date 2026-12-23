package db

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// RunMigrations applies all ordered .sql schema migrations in migrationsDir exactly once,
// tracked via the schema_migrations table, and runs 002_seed_quizzes.sql if the quizzes table is empty.
func RunMigrations(database *sql.DB, migrationsDir string) error {
	if database == nil {
		return fmt.Errorf("database handle is nil")
	}

	_, err := database.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("create schema_migrations table: %w", err)
	}

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("read migrations directory %q: %w", migrationsDir, err)
	}

	var schemaFiles []string
	var seedFile string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		name := entry.Name()
		// Skip demo stats script from automatic startup; run seed separately only when empty
		if strings.Contains(name, "demo_stats") {
			continue
		}
		if strings.Contains(name, "seed_quizzes") {
			seedFile = name
			continue
		}
		schemaFiles = append(schemaFiles, name)
	}
	sort.Strings(schemaFiles)

	for _, filename := range schemaFiles {
		var alreadyApplied bool
		if err := database.QueryRow(
			`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)`,
			filename,
		).Scan(&alreadyApplied); err != nil {
			return err
		}
		if alreadyApplied {
			continue
		}

		sqlBytes, err := os.ReadFile(filepath.Join(migrationsDir, filename))
		if err != nil {
			return fmt.Errorf("read migration %s: %w", filename, err)
		}

		if _, err := database.Exec(string(sqlBytes)); err != nil {
			return fmt.Errorf("execute migration %s: %w", filename, err)
		}

		if _, err := database.Exec(`INSERT INTO schema_migrations (version) VALUES ($1) ON CONFLICT DO NOTHING`, filename); err != nil {
			return fmt.Errorf("record migration %s: %w", filename, err)
		}
		slog.Info("Applied database migration", "file", filename)
	}

	// Seed default quizzes once on a fresh database
	if seedFile != "" {
		var quizCount int
		if err := database.QueryRow(`SELECT COUNT(*) FROM quizzes`).Scan(&quizCount); err == nil && quizCount == 0 {
			sqlBytes, err := os.ReadFile(filepath.Join(migrationsDir, seedFile))
			if err != nil {
				return fmt.Errorf("read seed %s: %w", seedFile, err)
			}
			if _, err := database.Exec(string(sqlBytes)); err != nil {
				return fmt.Errorf("execute seed %s: %w", seedFile, err)
			}
			slog.Info("Seeded initial quizzes", "file", seedFile)
		}
	}

	return nil
}
