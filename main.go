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
	r.Static("/uploads", "./uploads")

	// Публичные маршруты
	r.GET("/", handlers.ShowHomePage)
	r.GET("/login", handlers.ShowLoginPage)
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)
	r.POST("/logout", handlers.Logout)

	// Группа для любого авторизованного пользователя (клиент или админ)
	authGroup := r.Group("/")
	authGroup.Use(middleware.AuthRequired())
	{
		authGroup.POST("/profile/update", handlers.UpdateProfile)
		authGroup.POST("/checkout", handlers.CreateBooking)
		authGroup.GET("/profile", handlers.ShowProfilePage)
		authGroup.POST("/profile/avatar", handlers.UploadAvatar)
	}

	// Защищенная группа только для админа
	adminGroup := r.Group("/admin")
	adminGroup.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		adminGroup.GET("", handlers.ShowAdminPage)

		// CRUD для водоемов (Locations)
		adminGroup.GET("/locations", handlers.GetLocations)
		adminGroup.POST("/locations", handlers.CreateLocation)
		adminGroup.PUT("/locations/:id", handlers.UpdateLocation)
		adminGroup.DELETE("/locations/:id", handlers.DeleteLocation)

		// CRUD для расходников (Supplies)
		adminGroup.GET("/supplies", handlers.GetSupplies)
		adminGroup.POST("/supplies", handlers.CreateSupply)
		adminGroup.PUT("/supplies/:id", handlers.UpdateSupply)
		adminGroup.DELETE("/supplies/:id", handlers.DeleteSupply)
	}

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}
