package handlers

import (
	"1lab/database"
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Хэширование пароля с помощью bcrypt
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// Register обрабатывает POST-запрос на регистрацию нового пользователя
func Register(c *gin.Context) {
	username := strings.TrimSpace(c.PostForm("username"))
	password := c.PostForm("password")

	if username == "" || len(password) < 4 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Логин не может быть пустым, а пароль должен быть от 4 символов"})
		return
	}

	// Проверяем, не занят ли логин
	var existingID int
	err := database.DB.QueryRow("SELECT id FROM users WHERE username = ?", username).Scan(&existingID)
	if err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Пользователь с таким логином уже существует"})
		return
	} else if err != sql.ErrNoRows {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки базы данных"})
		return
	}

	// Хэшируем пароль
	hashedPassword, err := hashPassword(password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при шифровании пароля"})
		return
	}

	// Сохраняем пользователя в БД с ролью 'client' по умолчанию
	_, err = database.DB.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, 'client')", username, hashedPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось создать пользователя"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Пользователь успешно зарегистрирован!"})
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// Login обрабатывает вход пользователя и устанавливает куки
func Login(c *gin.Context) {
	username := strings.TrimSpace(c.PostForm("username"))
	password := c.PostForm("password")

	var id int
	var hashedPassword, role string

	// Ищем пользователя в БД
	err := database.DB.QueryRow("SELECT id, password, role FROM users WHERE username = ?", username).Scan(&id, &hashedPassword, &role)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Неверный логин или пароль"})
		return
	}

	// Сверяем пароль
	if !checkPasswordHash(password, hashedPassword) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Неверный логин или пароль"})
		return
	}

	// Устанавливаем куки на 24 часа (86400 секунд)
	// Формат значения: "id:role" (например, "1:client" или "2:admin")
	cookieValue := fmt.Sprintf("%d:%s", id, role)
	c.SetCookie("session_user", cookieValue, 86400, "/", "localhost", false, true)

	c.JSON(http.StatusOK, gin.H{
		"message": "Вход выполнен успешно!",
		"role":    role,
	})
}

// Logout удаляет куки сессии
func Logout(c *gin.Context) {
	c.SetCookie("session_user", "", -1, "/", "localhost", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "Вы вышли из системы"})
}
