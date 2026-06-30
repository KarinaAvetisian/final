package api

import (
	"log"
	"net/http"

	"go1f/pkg/db"
)

func DoneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "Не указан идентификатор")
		return
	}

	t, err := db.GetTask(id)
	if err != nil {
		log.Printf("ошибка получения задачи %s из базы данных: %v", id, err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}
	if t == nil {
		writeError(w, http.StatusNotFound, "Задача не найдена")
		return
	}

	if t.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			log.Printf("ошибка удаления задачи %s: %v", id, err)
			writeError(w, http.StatusInternalServerError, "Не удалось удалить задачу")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{})
		return
	}

	now := parseContextTime(r)
	todayStr := now.Format(dateFormat)

	next, err := NextDate(todayStr, t.Date, t.Repeat)
	if err != nil || next == "" {
		log.Printf("ошибка расчета следующей даты для задачи %s (правило: %s): %v", id, t.Repeat, err)
		writeError(w, http.StatusBadRequest, "Правило повторения указано в неправильном формате")
		return
	}

	// Обновляем дату в базе данных
	if err := db.UpdateDate(id, next); err != nil {
		log.Printf("ошибка обновления даты задачи %s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "Не удалось обновить задачу")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{})
}
