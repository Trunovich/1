package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"1lab/database"
	"1lab/models"
	"1lab/session"

	"github.com/gin-gonic/gin"
)

type CheckoutSupplyItem struct {
	ID       int `json:"id"`
	Quantity int `json:"quantity"`
}

type CheckoutRequest struct {
	LocationID int                  `json:"location_id"`
	Supplies   []CheckoutSupplyItem `json:"supplies"`
}

// Структура для отображения истории заказов в профиле
type ProfileBookingView struct {
	ID           int
	LocationName string
	TotalPrice   float64
	CreatedAt    string
	SuppliesList string
}

// Вспомогательная функция для получения данных текущего пользователя из куки
func getCurrentUser(c *gin.Context) (isLoggedIn bool, userID string, username string, role string, avatar string) {
	cookie, err := c.Cookie("session_user")
	if err != nil || cookie == "" {
		return false, "", "", "", ""
	}
	payload, ok := session.Verify(cookie)
	if !ok {
		return false, "", "", "", ""
	}

	parts := strings.Split(payload, ":")
	if len(parts) != 2 {
		return false, "", "", "", ""
	}

	userID = parts[0]
	err = database.DB.QueryRow("SELECT username, role, COALESCE(avatar, '') FROM users WHERE id = ?", userID).Scan(&username, &role, &avatar)
	if err != nil {
		return false, "", "", "", ""
	}

	return true, userID, username, role, avatar
}

// ShowHomePage рендерит главную страницу с витриной и корзиной
func ShowHomePage(c *gin.Context) {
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

	isLoggedIn, _, username, userRole, avatar := getCurrentUser(c)

	c.HTML(http.StatusOK, "index.html", gin.H{
		"Locations":  locations,
		"Supplies":   supplies,
		"IsLoggedIn": isLoggedIn,
		"UserRole":   userRole,
		"Username":   username,
		"Avatar":     avatar,
	})
}

// ShowLoginPage отдает страницу входа и регистрации
func ShowLoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

// ShowProfilePage отдает личный кабинет пользователя с историей путевок
func ShowProfilePage(c *gin.Context) {
	isLoggedIn, userID, username, userRole, avatar := getCurrentUser(c)
	if !isLoggedIn {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	rows, err := database.DB.Query(`
		SELECT b.id, l.name, b.total_price, b.created_at
		FROM bookings b
		JOIN locations l ON b.location_id = l.id
		WHERE b.user_id = ?
		ORDER BY b.created_at DESC
	`, userID)
	if err != nil {
		c.String(http.StatusInternalServerError, "Ошибка загрузки истории путевок")
		return
	}
	defer rows.Close()

	var bookings []ProfileBookingView
	for rows.Next() {
		var b ProfileBookingView
		if err := rows.Scan(&b.ID, &b.LocationName, &b.TotalPrice, &b.CreatedAt); err != nil {
			continue
		}

		// Подтягиваем список купленных снастей для этой путевки
		supRows, err := database.DB.Query(`
			SELECT s.name, bs.quantity
			FROM booking_supplies bs
			JOIN supplies s ON bs.supply_id = s.id
			WHERE bs.booking_id = ?
		`, b.ID)
		if err == nil {
			var items []string
			for supRows.Next() {
				var sName string
				var qty int
				if err := supRows.Scan(&sName, &qty); err == nil {
					items = append(items, fmt.Sprintf("%s (%d шт.)", sName, qty))
				}
			}
			_ = supRows.Err()
			supRows.Close()
			if len(items) > 0 {
				b.SuppliesList = strings.Join(items, ", ")
			} else {
				b.SuppliesList = "Без доп. снастей"
			}
		}

		bookings = append(bookings, b)
	}
	if err := rows.Err(); err != nil {
		c.String(http.StatusInternalServerError, "Ошибка чтения истории путевок")
		return
	}

	c.HTML(http.StatusOK, "profile.html", gin.H{
		"Username": username,
		"UserRole": userRole,
		"Avatar":   avatar,
		"Bookings": bookings,
	})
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

	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка запуска транзакции БД"})
		return
	}
	defer tx.Rollback()

	var totalPrice float64
	err = tx.QueryRow("SELECT price FROM locations WHERE id = ?", req.LocationID).Scan(&totalPrice)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Выбранный водоем не найден"})
		return
	}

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

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка завершения заказа"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "Путевка успешно оформлена!",
		"booking_id": bookingID,
	})
}
