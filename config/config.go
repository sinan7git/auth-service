package config

import (
    "log"
    "os"
    "github.com/joho/godotenv"
)

type Config struct {
    DBHost     string
    DBPort     string
    DBUser     string
    DBPassword string
    DBName     string
    JWTSecret  string
    ServerPort string
}

func LoadConfig() *Config {
    // Load .env file (for local development)
    godotenv.Load()

    config := &Config{
        DBHost:     getEnv("DB_HOST", "localhost"),
        DBPort:     getEnv("DB_PORT", "5432"),
        DBUser:     getEnv("DB_USER", "postgres"),
        DBPassword: getEnv("DB_PASSWORD", "root"),
        DBName:     getEnv("DB_NAME", "authdb"),
        JWTSecret:  getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
        ServerPort: getEnv("SERVER_PORT", "8080"),
    }

    log.Println("✅ Configuration loaded")
    return config
}

func getEnv(key, fallback string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return fallback
}