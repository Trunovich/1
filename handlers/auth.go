package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"1lab/database"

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
