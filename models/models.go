package models

import "time"

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"`
	Role     string `json:"role"` // "admin" или "client"
}

type Location struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

type Supply struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"` // Остаток на складе
}

type Booking struct {
	ID         int       `json:"id"`
	UserID     int       `json:"user_id"`
	LocationID int       `json:"location_id"`
	TotalPrice float64   `json:"total_price"`
	CreatedAt  time.Time `json:"created_at"`
}

type BookingSupply struct {
	BookingID int `json:"booking_id"`
	SupplyID  int `json:"supply_id"`
	Quantity  int `json:"quantity"`
}
