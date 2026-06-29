package api

import (
	"encoding/json"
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

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")

	search := r.URL.Query().Get("search")
	tasks, err := db.GetTasks(defaultTasksLimit, search)
	if err != nil {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	if tasks == nil {
		tasks = []*db.Task{}
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(tasksResponse{Tasks: tasks})
}
