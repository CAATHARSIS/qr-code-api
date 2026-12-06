// Package database provides database connection
package database

import (
	"fmt"
	"time"

	"github.com/CAATHARSIS/qr-code-api/internal/config"

	"github.com/jmoiron/sqlx"
)

// NewPostgresDB creates new connection for db
func NewPostgresDB(cfg *config.Config) (*sqlx.DB, error) {
	conStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	db, err := sqlx.Open("postgres", conStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	return db, nil
}
