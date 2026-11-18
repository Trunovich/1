package main

import (
	"1lab/database"
	"1lab/handlers"
	"1lab/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	database.InitDB()
	defer database.DB.Close()

	r := gin.Default()

	// Публичные маршруты
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)
	r.POST("/logout", handlers.Logout)

	// Защищенная группа для админа (проверка входа + проверка роли)
	adminGroup := r.Group("/admin")
	adminGroup.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		adminGroup.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "Добро пожаловать в панель администратора!"})
		})
	}

	r.Run(":8080")
}
