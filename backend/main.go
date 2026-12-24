package main

import (
	"net/http"

	"backend/handler"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.POST("/ask", handler.Ask)
	r.GET("/sales", handler.Sales)
	r.POST("/ask_with_tools", handler.AskWithTools)

	_ = r.Run(":8080")
}
