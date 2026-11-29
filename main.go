package main

import (
	"1lab/database"
	"1lab/handlers"
	"1lab/middleware"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	database.InitDB()
	defer database.DB.Close()

	r := gin.Default()

	r.LoadHTMLGlob("templates/*")

	r.GET("/", handlers.ShowHomePage)
	r.GET("/login", handlers.ShowLoginPage)

	// Публичные маршруты
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)
	r.POST("/logout", handlers.Logout)

	// Защищенная группа для админа (проверка входа + проверка роли)
	adminGroup := r.Group("/admin")
	adminGroup.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		// CRUD для водоемов (Locations)
		adminGroup.GET("/locations", handlers.GetLocations)
		adminGroup.POST("/locations", handlers.CreateLocation)
		adminGroup.PUT("/locations/:id", handlers.UpdateLocation)
		adminGroup.DELETE("/locations/:id", handlers.DeleteLocation)

		adminGroup.GET("/supplies", handlers.GetSupplies)
		adminGroup.POST("/supplies", handlers.CreateSupply)
		adminGroup.PUT("/supplies/:id", handlers.UpdateSupply)
		adminGroup.DELETE("/supplies/:id", handlers.DeleteSupply)
	}

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}

}
