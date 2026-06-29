package api

import (
	"encoding/json"
	"net/http"
	"time"

	"go1f/pkg/db"
)

// DoneTaskHandler обрабатывает POST /api/task/done
func DoneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")

	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, "Не указан идентификатор")
		return
	}

	t, err := db.GetTask(id)
	if err != nil || t == nil {
		writeError(w, "Задача не найдена")
		return
	}

	// Одноразовая задача удаляется
	if t.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeError(w, "Задача не найдена")
			return
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{})
		return
	}

	// Считываем "сегодня" (тест дергает реальное системное время вашего ПК)
	nowStr := r.URL.Query().Get("now")
	var now time.Time
	if nowStr != "" {
		var errNow error
		now, errNow = time.Parse("20060102", nowStr)
		if errNow != nil {
			now = time.Now()
		}
	} else {
		now = time.Now()
	}
	todayStr := now.Format("20060102")

	// Расчет следующей даты через нашу боевую функцию NextDate
	next, err := NextDate(todayStr, t.Date, t.Repeat)
	if err != nil || next == "" {
		writeError(w, "Правило повторения указано в неправильном формате")
		return
	}

	// Обновляем дату в базе данных
	if err := db.UpdateDate(id, next); err != nil {
		writeError(w, err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{})
}
