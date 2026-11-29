package handlers

import (
	"net/http"
	"strings"

	"1lab/database"
	"1lab/models"

	"github.com/gin-gonic/gin"
)

// ShowHomePage рендерит главную страницу с карточками водоемов и списком снастей
func ShowHomePage(c *gin.Context) {
	// 1. Получаем все водоемы
	locRows, err := database.DB.Query("SELECT id, name, description, price FROM locations")
	if err != nil {
		c.String(http.StatusInternalServerError, "Ошибка загрузки водоемов")
		return
	}
	defer locRows.Close()

	var locations []models.Location
	for locRows.Next() {
		var l models.Location
		if err := locRows.Scan(&l.ID, &l.Name, &l.Description, &l.Price); err == nil {
			locations = append(locations, l)
		}
	}
	if err := locRows.Err(); err != nil {
		c.String(http.StatusInternalServerError, "Ошибка чтения списка водоемов")
		return
	}

	// 2. Получаем все расходники, которые есть в наличии (stock > 0)
	supRows, err := database.DB.Query("SELECT id, name, price, stock FROM supplies WHERE stock > 0")
	if err != nil {
		c.String(http.StatusInternalServerError, "Ошибка загрузки расходников")
		return
	}
	defer supRows.Close()

	var supplies []models.Supply
	for supRows.Next() {
		var s models.Supply
		if err := supRows.Scan(&s.ID, &s.Name, &s.Price, &s.Stock); err == nil {
			supplies = append(supplies, s)
		}
	}

	if err := supRows.Err(); err != nil {
		c.String(http.StatusInternalServerError, "Ошибка чтения списка расходников")
		return
	}

	// 3. Проверяем, вошел ли пользователь (чтобы показать нужные кнопки в шапке)
	isLoggedIn := false
	userRole := ""
	if cookie, err := c.Cookie("session_user"); err == nil && cookie != "" {
		parts := strings.Split(cookie, ":")
		if len(parts) == 2 {
			isLoggedIn = true
			userRole = parts[1]
		}
	}

	c.HTML(http.StatusOK, "index.html", gin.H{
		"Locations":  locations,
		"Supplies":   supplies,
		"IsLoggedIn": isLoggedIn,
		"UserRole":   userRole,
	})
}

// ShowLoginPage отдает страницу входа и регистрации
func ShowLoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}
