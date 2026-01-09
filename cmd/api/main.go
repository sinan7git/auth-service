package main

import (
    "log"
    "github.com/gin-gonic/gin"
    "github.com/sinan7git/auth-service/config"
    "github.com/sinan7git/auth-service/internal/database"
    "github.com/sinan7git/auth-service/internal/handlers"
    "github.com/sinan7git/auth-service/internal/middleware"
    "github.com/sinan7git/auth-service/pkg/utils"
)

func main() {
    // Load configuration
    cfg := config.LoadConfig()

    // Initialize JWT secret
    utils.InitJWT(cfg.JWTSecret)

    // Connect to database
    if err := database.InitDB(cfg); err != nil {
        log.Fatal("Failed to initialize database:", err)
    }

    // Setup Gin router
    router := gin.Default()

    // Health check endpoint
    router.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "healthy"})
    })

    // Public routes (no authentication required)
    public := router.Group("/api/v1")
    {
        public.POST("/register", handlers.Register)
        public.POST("/login", handlers.Login)
    }

    // Protected routes (authentication required)
    protected := router.Group("/api/v1")
    protected.Use(middleware.AuthMiddleware())
    {
        protected.GET("/profile", handlers.GetProfile)
    }

    // Start server
    log.Printf("🚀 Server starting on port %s", cfg.ServerPort)
    if err := router.Run(":" + cfg.ServerPort); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}