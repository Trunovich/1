package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"1lab/database"
	"1lab/models"

	"github.com/gin-gonic/gin"
)

// Структуры для приема JSON-корзины от клиента
type CheckoutSupplyItem struct {
	ID       int `json:"id"`
	Quantity int `json:"quantity"`
}

type CheckoutRequest struct {
	LocationID int                  `json:"location_id"`
	Supplies   []CheckoutSupplyItem `json:"supplies"`
}

// ShowHomePage рендерит главную страницу с карточками водоемов, снастями и корзиной
func ShowHomePage(c *gin.Context) {
	// 1. Получаем водоемы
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

	// 2. Получаем расходники в наличии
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

	// 3. Проверяем сессию и достаем имя пользователя из БД
	isLoggedIn := false
	userRole := ""
	username := ""
	if cookie, err := c.Cookie("session_user"); err == nil && cookie != "" {
		parts := strings.Split(cookie, ":")
		if len(parts) == 2 {
			isLoggedIn = true
			userRole = parts[1]
			_ = database.DB.QueryRow("SELECT username FROM users WHERE id = ?", parts[0]).Scan(&username)
		}
	}

	c.HTML(http.StatusOK, "index.html", gin.H{
		"Locations":  locations,
		"Supplies":   supplies,
		"IsLoggedIn": isLoggedIn,
		"UserRole":   userRole,
		"Username":   username,
	})
}

// ShowLoginPage отдает страницу входа и регистрации
func ShowLoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

// CreateBooking оформляет путевку и списывает расходники со склада в транзакции
func CreateBooking(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Войдите в аккаунт для оформления заказа"})
		return
	}

	var req CheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.LocationID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные данные заказа или не выбран водоем"})
		return
	}

	// Начинаем SQL-транзакцию
	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка запуска транзакции БД"})
		return
	}
	defer tx.Rollback() // Откатит изменения, если где-то произойдет ошибка

	// 1. Проверяем водоем и берем его актуальную цену из БД
	var totalPrice float64
	err = tx.QueryRow("SELECT price FROM locations WHERE id = ?", req.LocationID).Scan(&totalPrice)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Выбранный водоем не найден"})
		return
	}

	// 2. Проверяем остатки расходников и считаем общую сумму
	for _, item := range req.Supplies {
		if item.Quantity <= 0 {
			continue
		}
		var price float64
		var stock int
		var name string
		err := tx.QueryRow("SELECT name, price, stock FROM supplies WHERE id = ?", item.ID).Scan(&name, &price, &stock)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Товар не найден"})
			return
		}
		if stock < item.Quantity {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Недостаточно товара '%s' на складе (доступно: %d)", name, stock)})
			return
		}
		totalPrice += price * float64(item.Quantity)
	}

	// 3. Создаем запись в таблице bookings
	res, err := tx.Exec("INSERT INTO bookings (user_id, location_id, total_price) VALUES (?, ?, ?)", userID, req.LocationID, totalPrice)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка сохранения путевки"})
		return
	}
	bookingID, err := res.LastInsertId()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения номера путевки"})
		return
	}

	// 4. Записываем товары в booking_supplies и уменьшаем остаток на складе
	for _, item := range req.Supplies {
		if item.Quantity <= 0 {
			continue
		}
		_, err := tx.Exec("INSERT INTO booking_supplies (booking_id, supply_id, quantity) VALUES (?, ?, ?)", bookingID, item.ID, item.Quantity)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка привязки снастей к путевке"})
			return
		}
		_, err = tx.Exec("UPDATE supplies SET stock = stock - ? WHERE id = ?", item.Quantity, item.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка списания товара со склада"})
			return
		}
	}

	// Фиксируем транзакцию
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка завершения заказа"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "Путевка успешно оформлена!",
		"booking_id": bookingID,
	})
}

// ShowProfilePage отображает личный кабинет (наполним HTML в следующем шаге)
func ShowProfilePage(c *gin.Context) {
	c.String(http.StatusOK, "Страница профиля в разработке")
}
