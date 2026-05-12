package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
	NIK      string `json:"nik"`
	Nama     string `json:"nama"`
}

func register(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request",
		})
		return
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "error hashing password",
		})
		return
	}
	log.Printf("Generated hash: %s (length: %d)", string(hashedPassword), len(hashedPassword))
	_, err = db.Exec("INSERT INTO users (username, password, nik, nama) VALUES (:1, :2, :3, :4)", user.Username, hashedPassword, user.NIK, user.Nama)
	if err != nil {
		log.Printf("Database insert error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "error saving user to database",
			"error":   err.Error(),
		})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "user registered successfully",
	})
}

func login(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request",
		})
		return
	}
	var dbPassword string
	err := db.QueryRow("SELECT password FROM users WHERE username = :1", user.Username).Scan(&dbPassword)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("User not found: %s", user.Username)
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "invalid username or password",
			})
			return
		}
		log.Printf("Database query error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "error querying database",
			"error":   err.Error(),
		})
		return
	}
	log.Printf("User found: %s, stored hash length: %d", user.Username, len(dbPassword))
	err = bcrypt.CompareHashAndPassword([]byte(dbPassword), []byte(user.Password))
	if err != nil {
		log.Printf("Password comparison failed for user %s: %v", user.Username, err)
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "invalid username or password",
		})
		return
	}

	// Generate JWT token
	token, err := GenerateJWT(user.Username)
	if err != nil {
		log.Printf("Error generating JWT: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "error generating token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "login successful",
		"token":   token,
	})
}
func getUsers(c *gin.Context) {
	// Get username dari token (set oleh middleware)
	usernameFromToken, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "unauthorized",
		})
		return
	}
	log.Printf("Authenticated user: %v", usernameFromToken)

	rows, err := db.Query("SELECT username FROM users")
	if err != nil {
		log.Printf("Database query error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "error querying database",
			"error":   err.Error(),
		})
		return
	}
	defer rows.Close()

	var users []string
	for rows.Next() {
		var username string
		if err := rows.Scan(&username); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "error scanning user from database",
			})
			return
		}
		users = append(users, username)
	}
	c.JSON(http.StatusOK, gin.H{
		"authenticated_user": usernameFromToken,
		"users":              users,
	})
}
func publicData(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "this is public data",
	})
}
