package handlers

import (
    "database/sql"
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/sinan7git/auth-service/internal/database"
    "github.com/sinan7git/auth-service/internal/models"
    "github.com/sinan7git/auth-service/pkg/utils"
)

// Register creates a new user
func Register(c *gin.Context) {
    var req models.RegisterRequest

    // Validate request body
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Hash password
    hashedPassword, err := utils.HashPassword(req.Password)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
        return
    }

    // Insert user into database
    query := `INSERT INTO users (email, password) VALUES ($1, $2) RETURNING id, created_at`
    var user models.User
    err = database.DB.QueryRow(query, req.Email, hashedPassword).Scan(&user.ID, &user.CreatedAt)
    
    if err != nil {
        c.JSON(http.StatusConflict, gin.H{"error": "Email already exists"})
        return
    }

    user.Email = req.Email
    c.JSON(http.StatusCreated, gin.H{
        "message": "User registered successfully",
        "user":    user,
    })
}

// Login authenticates user and returns JWT
func Login(c *gin.Context) {
    var req models.LoginRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Find user by email
    var user models.User
    query := `SELECT id, email, password, created_at FROM users WHERE email = $1`
    err := database.DB.QueryRow(query, req.Email).Scan(&user.ID, &user.Email, &user.Password, &user.CreatedAt)

    if err == sql.ErrNoRows {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }

    // Check password
    if !utils.CheckPassword(req.Password, user.Password) {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }

    // Generate JWT token
    token, err := utils.GenerateToken(user.ID, user.Email)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
        return
    }

    c.JSON(http.StatusOK, models.LoginResponse{
        Token: token,
        User:  user,
    })
}

// GetProfile returns user info (protected endpoint)
func GetProfile(c *gin.Context) {
    // Get user from context (set by middleware)
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    var user models.User
    query := `SELECT id, email, created_at FROM users WHERE id = $1`
    err := database.DB.QueryRow(query, userID).Scan(&user.ID, &user.Email, &user.CreatedAt)

    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }

    c.JSON(http.StatusOK, user)
}