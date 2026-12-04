package middleware

import (
	"1lab/database"
	"1lab/session"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthRequired проверяет подпись куки и вошел ли пользователь в систему
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie("session_user")
		if err != nil || cookie == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Необходима авторизация"})
			c.Abort()
			return
		}

		payload, ok := session.Verify(cookie)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Некорректная или поддельная сессия"})
			c.Abort()
			return
		}

		parts := strings.Split(payload, ":")
		if len(parts) != 2 || parts[0] == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Некорректные данные сессии"})
			c.Abort()
			return
		}

		c.Set("user_id", parts[0])
		c.Set("user_role", parts[1])
		c.Next()
	}
}

// AdminRequired пропускает только пользователей с актуальной ролью "admin" в БД
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Необходима авторизация"})
			c.Abort()
			return
		}

		var dbRole string
		err := database.DB.QueryRow("SELECT role FROM users WHERE id = ?", userID).Scan(&dbRole)
		if err != nil || dbRole != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ запрещен: требуются права администратора"})
			c.Abort()
			return
		}

		c.Set("user_role", dbRole)
		c.Next()
	}
}
