package main

import "github.com/gin-gonic/gin"

func main() {
	connectDatabase()
	r := gin.Default()
	r.POST("/register", register)
	r.POST("/login", login)
	r.GET("/public", publicData)

	auth := r.Group("/api")
	auth.Use(authMiddleware())
	auth.GET("/users", getUsers)
	r.Run(":8080")
}
