package database

import (
    "database/sql"
    "fmt"
    "log"
    _ "github.com/lib/pq"
    "github.com/sinan7git/auth-service/config"
)

var DB *sql.DB

func InitDB(cfg *config.Config) error {
    connStr := fmt.Sprintf(
        "host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
    )

    var err error
    DB, err = sql.Open("postgres", connStr)
    if err != nil {
        return fmt.Errorf("failed to connect to database: %w", err)
    }

    // Test connection
    if err = DB.Ping(); err != nil {
        return fmt.Errorf("failed to ping database: %w", err)
    }

    log.Println("✅ Database connected successfully")

    // Create users table if not exists
    if err = createTables(); err != nil {
        return err
    }

    return nil
}

func createTables() error {
    query := `
    CREATE TABLE IF NOT EXISTS users (
        id SERIAL PRIMARY KEY,
        email VARCHAR(255) UNIQUE NOT NULL,
        password VARCHAR(255) NOT NULL,
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );`

    _, err := DB.Exec(query)
    if err != nil {
        return fmt.Errorf("failed to create tables: %w", err)
    }

    log.Println("✅ Database tables ready")
    return nil
}