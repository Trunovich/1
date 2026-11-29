package database

import (
	"database/sql"
	"log"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite", "./fishing.db")
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatalf("БД недоступна: %v", err)
	}

	// Включаем поддержку внешних ключей
	_, err = DB.Exec("PRAGMA foreign_keys = ON;")
	if err != nil {
		log.Fatalf("Ошибка включения Foreign Keys: %v", err)
	}

	createTables()
	seedAdmin()
	_, _ = DB.Exec("ALTER TABLE users ADD COLUMN avatar TEXT DEFAULT '';")
}

func createTables() {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'client',
			avatar TEXT DEFAULT ''
		);`,

		`CREATE TABLE IF NOT EXISTS locations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			description TEXT,
			price REAL NOT NULL
		);`,

		`CREATE TABLE IF NOT EXISTS supplies (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			price REAL NOT NULL,
			stock INTEGER NOT NULL DEFAULT 0
		);`,

		`CREATE TABLE IF NOT EXISTS bookings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			location_id INTEGER NOT NULL,
			total_price REAL NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(user_id) REFERENCES users(id),
			FOREIGN KEY(location_id) REFERENCES locations(id)
		);`,

		`CREATE TABLE IF NOT EXISTS booking_supplies (
			booking_id INTEGER NOT NULL,
			supply_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL,
			PRIMARY KEY (booking_id, supply_id),
			FOREIGN KEY(booking_id) REFERENCES bookings(id) ON DELETE CASCADE,
			FOREIGN KEY(supply_id) REFERENCES supplies(id)
		);`,
	}

	for _, query := range queries {
		_, err := DB.Exec(query)
		if err != nil {
			log.Fatalf("Ошибка создания таблицы: %v\nЗапрос: %s", err, query)
		}
	}
	log.Println("База данных и таблицы успешно инициализированы!")
}

func seedAdmin() {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), 14) // будет в коде, но на практике так не делается
	if err != nil {
		log.Printf("Ошибка хэширования пароля админа: %v", err)
		return
	}

	_, err = DB.Exec(
		"INSERT OR IGNORE INTO users (username, password, role) VALUES (?, ?, 'admin')",
		"admin",
		string(hashedPassword),
	)
	if err != nil {
		log.Printf("Ошибка создания админа: %v", err)
	}
}
