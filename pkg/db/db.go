package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

// Глобальная переменная для подключения к базе данных
var DB *sql.DB

const tableSchema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(255) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);`

const indexSchema = `CREATE INDEX IF NOT EXISTS idx_date ON scheduler(date);`

func InitDB(dbFile string) error {
	_, err := os.Stat(dbFile)
	if os.IsNotExist(err) {
		fmt.Println("Таблица отсутствует, создаем...")
	}

	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("невозможно открыть таблицу: %v", err)
	}

	if DB == nil {
		return fmt.Errorf("ошибка: дескриптор БД равен nil")
	}

	if err := DB.Ping(); err != nil {
		return fmt.Errorf("ошибка пинга БД: %v", err)
	}

	if _, err := DB.Exec(tableSchema); err != nil {
		return fmt.Errorf("ошибка создания таблицы: %v", err)
	}

	if _, err := DB.Exec(indexSchema); err != nil {
		return fmt.Errorf("ошибка создания индекса: %v", err)
	}

	return nil
}

func GetDB() *sql.DB {
	return DB
}
