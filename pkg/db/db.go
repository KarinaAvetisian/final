package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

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
		log.Println("Таблица отсутствует, создаем...")
	}

	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("невозможно открыть таблицу: %w", err)
	}

	if DB == nil {
		return fmt.Errorf("ошибка: дескриптор БД равен nil")
	}

	if err := DB.Ping(); err != nil {
		DB.Close()
		return fmt.Errorf("ошибка пинга БД: %w", err)
	}

	if _, err := DB.Exec(tableSchema); err != nil {
		DB.Close()
		return fmt.Errorf("ошибка создания таблицы: %w", err)
	}

	if _, err := DB.Exec(indexSchema); err != nil {
		DB.Close()
		return fmt.Errorf("ошибка создания индекса: %w", err)
	}

	return nil
}

func GetDB() *sql.DB {
	return DB
}
