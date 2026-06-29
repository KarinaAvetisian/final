package main

import (
	"log"
	"net/http"
	"os"

	"go1f/pkg/api"
	"go1f/pkg/db"
)

func main() {
	dbFile := "scheduler.db"
	err := db.InitDB(dbFile)
	if err != nil {
		log.Fatalf("ошибка инициализации базы данных: %v", err)
	}
	defer db.DB.Close()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	// Создаем изолированный роутер, чтобы файловый сервер не перехватывал API-маршруты
	mux := http.NewServeMux()

	// 1. Раздача статики фронтенда
	webDir := "./web"
	fileServer := http.FileServer(http.Dir(webDir))
	mux.Handle("/", fileServer)

	// 2. Регистрация API маршрутов
	mux.HandleFunc("/api/nextdate", api.NextDateHandler)
	mux.HandleFunc("/api/task", api.TaskHandler)
	mux.HandleFunc("/api/tasks", api.TasksHandler)
	mux.HandleFunc("/api/task/done", api.DoneTaskHandler) // <-- ДОБАВЬТЕ ЭТУ СТРОКУ

	log.Printf("запуск сервера http://localhost:%s/\n", port)

	// Запускаем сервер с нашим настроенным роутером mux
	err = http.ListenAndServe(":"+port, mux)
	if err != nil {
		log.Fatalf("сервер не запущен %v", err)
	}
}
