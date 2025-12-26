package main

import (
	"smartreply/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Route
	r.POST("/generate-reply", handler.GenerateReply)

	// Start server
	r.Run(":8080")
}
