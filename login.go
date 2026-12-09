package main

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

func login(c *gin.Context) {
	var user LoginInput

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// var err error
	var userID int
	var passwordHash, role string

	err := db.QueryRow(context.Background(),
		`SELECT id, password_hash, role FROM users WHERE email = $1`,
		user.Email,
	).Scan(&userID, &passwordHash, &role)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid email or password",
			"msg":   err.Error(),
		})
		return
	}
	if !checkPassword(user.Password, passwordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid email or password",
		})
	}

	jwtSecret := []byte("my_web_token_secret")
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not create token",
			"msg":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": signedToken})
}
