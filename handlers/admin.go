package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"1lab/database"
	"1lab/models"

	"github.com/gin-gonic/gin"
)

// GetLocations возвращает список всех водоемов
func GetLocations(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, name, description, price FROM locations")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения списка водоемов"})
		return
	}
	defer rows.Close()

	var locations []models.Location
	for rows.Next() {
		var loc models.Location
		if err := rows.Scan(&loc.ID, &loc.Name, &loc.Description, &loc.Price); err != nil {
			continue
		}
		locations = append(locations, loc)
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при чтении водоемов"})
		return
	}

	c.JSON(http.StatusOK, locations)
}

// CreateLocation добавляет новый водоем
func CreateLocation(c *gin.Context) {
	name := c.PostForm("name")
	description := c.PostForm("description")
	priceStr := c.PostForm("price")

	price, err := strconv.ParseFloat(priceStr, 64)
	if name == "" || err != nil || price < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите корректное название и цену водоема"})
		return
	}

	res, err := database.DB.Exec("INSERT INTO locations (name, description, price) VALUES (?, ?, ?)", name, description, price)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось добавить водоем"})
		return
	}

	id, err := res.LastInsertId()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить ID водоема"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Водоем успешно добавлен", "id": id})
}

// UpdateLocation обновляет данные водоема по ID
func UpdateLocation(c *gin.Context) {
	id := c.Param("id")
	name := c.PostForm("name")
	description := c.PostForm("description")
	priceStr := c.PostForm("price")

	price, err := strconv.ParseFloat(priceStr, 64)
	if name == "" || err != nil || price < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные данные для обновления"})
		return
	}

	res, err := database.DB.Exec("UPDATE locations SET name = ?, description = ?, price = ? WHERE id = ?", name, description, price, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка обновления водоема"})
		return
	}

	affected, err := res.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки результата обновления"})
		return
	}
	if affected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Водоем не найден"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Данные водоема обновлены"})
}

// DeleteLocation удаляет водоем по ID
func DeleteLocation(c *gin.Context) {
	id := c.Param("id")

	res, err := database.DB.Exec("DELETE FROM locations WHERE id = ?", id)
	if err != nil {
		if strings.Contains(strings.ToUpper(err.Error()), "FOREIGN KEY") {
			c.JSON(http.StatusConflict, gin.H{"error": "Нельзя удалять водоем на который оформлены путевки"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось удалить водоем"})
		return
	}
	affected, err := res.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки результата удаления"})
		return
	}
	if affected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Водоем не найден"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Водоем удален"})
}

func GetSupplies(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, name, price, stock FROM supplies")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения списка расходников"})
		return
	}
	defer rows.Close()

	var supplies []models.Supply
	for rows.Next() {
		var sup models.Supply
		if err := rows.Scan(&sup.ID, &sup.Name, &sup.Price, &sup.Stock); err != nil {
			continue
		}
		supplies = append(supplies, sup)
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при чтении расходников"})
		return
	}

	c.JSON(http.StatusOK, supplies)
}

// CreateSupply добавляет новый расходник на склад
func CreateSupply(c *gin.Context) {
	name := c.PostForm("name")
	priceStr := c.PostForm("price")
	stockStr := c.PostForm("stock")

	price, errPrice := strconv.ParseFloat(priceStr, 64)
	stock, errStock := strconv.Atoi(stockStr)

	if name == "" || errPrice != nil || price < 0 || errStock != nil || stock < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите корректное название, цену и остаток на складе"})
		return
	}

	res, err := database.DB.Exec("INSERT INTO supplies (name, price, stock) VALUES (?, ?, ?)", name, price, stock)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось добавить расходник"})
		return
	}

	id, err := res.LastInsertId()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить ID расходника"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Расходник добавлен", "id": id})
}

// UpdateSupply обновляет данные и остаток расходника по ID
func UpdateSupply(c *gin.Context) {
	id := c.Param("id")
	name := c.PostForm("name")
	priceStr := c.PostForm("price")
	stockStr := c.PostForm("stock")

	price, errPrice := strconv.ParseFloat(priceStr, 64)
	stock, errStock := strconv.Atoi(stockStr)

	if name == "" || errPrice != nil || price < 0 || errStock != nil || stock < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные данные для обновления"})
		return
	}

	res, err := database.DB.Exec("UPDATE supplies SET name = ?, price = ?, stock = ? WHERE id = ?", name, price, stock, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка обновления расходника"})
		return
	}

	affected, err := res.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки результата обновления"})
		return
	}
	if affected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Рассходник не найден"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Данные расходника обновлены"})
}

// DeleteSupply удаляет расходник по ID
func DeleteSupply(c *gin.Context) {
	id := c.Param("id")

	res, err := database.DB.Exec("DELETE FROM supplies WHERE id = ?", id)
	if err != nil {
		if strings.Contains(strings.ToUpper(err.Error()), "FOREIGN KEY") {
			c.JSON(http.StatusConflict, gin.H{"error": "Нельзя удалить расходник, который уже оформлен"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось удалить расходник"})
		return
	}

	affected, err := res.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки результата удаления"})
		return
	}
	if affected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Расходник не найден"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Расходник удален"})
}

func ShowAdminPage(c *gin.Context) {
	// Получаем водоемы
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
		c.String(http.StatusInternalServerError, "Ошибка чтения водоемов")
		return
	}

	// Получаем расходники
	supRows, err := database.DB.Query("SELECT id, name, price, stock FROM supplies")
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
		c.String(http.StatusInternalServerError, "Ошибка чтения расходников")
		return
	}

	c.HTML(http.StatusOK, "admin.html", gin.H{
		"Locations": locations,
		"Supplies":  supplies,
	})
}
