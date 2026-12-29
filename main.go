package main

import (
	"project/backend-api/db"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()

	router := gin.Default()

	router.GET("/", func(c *gin.Context) {

		c.JSON(200, gin.H{
			"message": "I Love you",
		})
	})

	router.Run(":3000")
}
