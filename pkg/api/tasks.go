package api

import (
	"log"
	"net/http"

	"go1f/pkg/db"
)

const (
	defaultTasksLimit = 50
)

type tasksResponse struct {
	Tasks []*db.Task `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")
	tasks, err := db.GetTasks(defaultTasksLimit, search)
	if err != nil {
		log.Printf("ошибка получения списка задач (search: %q): %v", search, err)
		writeError(w, http.StatusInternalServerError, "Ошибка при получении списка задач из базы данных")
		return
	}

	if tasks == nil {
		tasks = []*db.Task{}
	}

	writeJSON(w, http.StatusOK, tasksResponse{Tasks: tasks})
}
