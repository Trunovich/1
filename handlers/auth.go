package handlers

import (
	"1lab/database"
	"database/sql"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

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

// UpdateProfile обновляет логин и/или пароль после подтверждения текущим паролем
func UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Необходима авторизация"})
		return
	}

	currentPassword := c.PostForm("current_password")
	newUsername := strings.TrimSpace(c.PostForm("new_username"))
	newPassword := c.PostForm("new_password")

	if currentPassword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Введите текущий пароль для подтверждения"})
		return
	}

	// 1. Получаем текущие данные пользователя из БД
	var dbUsername, dbHash string
	err := database.DB.QueryRow("SELECT username, password FROM users WHERE id = ?", userID).Scan(&dbUsername, &dbHash)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Пользователь не найден"})
		return
	}

	// 2. Сверяем введенный текущий пароль с хэшем в базе
	if !checkPasswordHash(currentPassword, dbHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Неверный текущий пароль"})
		return
	}

	// 3. Проверяем и обновляем логин, если он изменился
	finalUsername := dbUsername
	if newUsername != "" && newUsername != dbUsername {
		var existingID int
		err := database.DB.QueryRow("SELECT id FROM users WHERE username = ? AND id != ?", newUsername, userID).Scan(&existingID)
		if err == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Этот логин уже занят"})
			return
		} else if err != sql.ErrNoRows {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки логина"})
			return
		}
		finalUsername = newUsername
	}

	// 4. Хэшируем новый пароль, если он указан
	finalHash := dbHash
	if newPassword != "" {
		if len(newPassword) < 4 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Новый пароль должен быть от 4 символов"})
			return
		}
		finalHash, err = hashPassword(newPassword)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка шифрования нового пароля"})
			return
		}
	}

	// 5. Сохраняем изменения в БД
	_, err = database.DB.Exec("UPDATE users SET username = ?, password = ? WHERE id = ?", finalUsername, finalHash, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось обновить профиль"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Данные профиля успешно обновлены!"})
}

// UploadAvatar загружает фото профиля в папку uploads и сохраняет путь в БД
func UploadAvatar(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Необходима авторизация"})
		return
	}

	// Достаем файл из поля формы с именем "avatar"
	file, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Файл не выбран или поврежден"})
		return
	}

	// Проверяем расширение файла
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Разрешены только картинки (JPG, PNG, WEBP)"})
		return
	}

	// Узнаем текущее имя пользователя из БД, чтобы назвать файл его именем
	var username string
	err = database.DB.QueryRow("SELECT username FROM users WHERE id = ?", userID).Scan(&username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Пользователь не найден"})
		return
	}

	// Формируем имя файла: имяпрофиля_меткавремени.расширение (например: fisher1_1732912345.png)
	filename := fmt.Sprintf("%s_%d%s", username, time.Now().Unix(), ext)
	savePath := filepath.Join("uploads", filename)

	// Сохраняем физический файл в папку uploads
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось сохранить файл на сервере"})
		return
	}

	// Записываем веб-путь (/uploads/имяфайла) в базу данных
	dbPath := "/uploads/" + filename
	_, err = database.DB.Exec("UPDATE users SET avatar = ? WHERE id = ?", dbPath, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось обновить путь к аватару в БД"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Фото профиля успешно обновлено!",
		"avatar":  dbPath,
	})
}
