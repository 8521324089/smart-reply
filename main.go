package main

import (
	"log"
	"smart-reply/config"
	"smart-reply/controller"
	"smart-reply/database"
	"smart-reply/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load environment variables from .env
	config.LoadEnv()
	database.ConnectDB()

	// Connect to database
	err := database.ConnectDB()
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	// Initialize Gin router
	r := gin.Default()

	// Public routes (no authentication)
	r.POST("/login", controller.Login)
	r.POST("/verify-otp", controller.VerifyOTP)

	// Protected routes (JWT middleware)
	auth := r.Group("/", middleware.JWTAuthMiddleware())
	auth.POST("/generate-reply", controller.GenerateReply)
	auth.POST("/message", controller.StoreMessage)
	auth.GET("/ws", controller.WSHandler) // WebSocket route

	// Run server on port 8080
	r.Run(":8080")
}
