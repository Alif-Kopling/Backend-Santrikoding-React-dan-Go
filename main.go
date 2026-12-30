package main

import (
	"time"

	"project/backend-api/controllers"
	"project/backend-api/db"
	"project/backend-api/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.POST("/api/login", controllers.Login)
	router.POST("/api/register", controllers.Register)
	router.GET("/api/users", middleware.AuthMiddleware(), controllers.FindUsers)
	router.POST("/api/users", middleware.AuthMiddleware(), controllers.CreateUser)
	router.GET("/api/users/:id", middleware.AuthMiddleware(), controllers.FindUserById)
	router.PUT("/api/users/:id", middleware.AuthMiddleware(), controllers.UpdateUser)
	router.DELETE("/api/users/:id", middleware.AuthMiddleware(), controllers.DeleteUser)

	router.GET("/", func(c *gin.Context) {

		c.JSON(200, gin.H{
			"message": "I Love you",
		})
	})

	router.Run(":3000")
}
