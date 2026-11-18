package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthRequired проверяет, вошел ли пользователь в систему
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie("session_user")
		if err != nil || cookie == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Необходима авторизация"})
			c.Abort()
			return
		}

		parts := strings.Split(cookie, ":")
		if len(parts) != 2 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Некорректная сессия"})
			c.Abort()
			return
		}

		// Сохраняем данные пользователя в контекст запроса, чтобы использовать их дальше
		c.Set("user_id", parts[0])
		c.Set("user_role", parts[1])
		c.Next()
	}
}

// AdminRequired пропускает только пользователей с ролью "admin"
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("user_role")
		if !exists || role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ запрещен: требуются права администратора"})
			c.Abort()
			return
		}
		c.Next()
	}
}
