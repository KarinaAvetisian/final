package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go1f/pkg/db"
)

const (
	dateFormat = "20060102"
)

const (
	errInvalidJSON = "Ошибка десериализации JSON"
	errMissingID   = "Не указан идентификатор"
)

type addTaskReq struct {
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func parseDate(s string, now time.Time) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || s == "today" {
		return now.Format(dateFormat), nil
	}
	if len(s) != 8 {
		return "", fmt.Errorf("дата представлена в формате, отличном от 20060102")
	}
	if _, err := time.Parse(dateFormat, s); err != nil {
		return "", fmt.Errorf("дата представлена в формате, отличном от 20060102")
	}
	return s, nil
}

func validRepeat(rep string) bool {
	rep = strings.TrimSpace(rep)
	if rep == "" || rep == "y" {
		return true
	}

	if strings.HasPrefix(rep, "d ") {
		parts := strings.Fields(rep)
		if len(parts) != 2 {
			return false
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil || n <= 0 || n > 400 {
			return false
		}
		return true
	}

	if strings.HasPrefix(rep, "w ") {
		list := strings.Split(strings.TrimSpace(rep[2:]), ",")
		if len(list) == 0 {
			return false
		}
		for _, x := range list {
			x = strings.TrimSpace(x)
			if x == "" {
				return false
			}
			n, err := strconv.Atoi(x)
			if err != nil || n < 1 || n > 7 {
				return false
			}
		}
		return true
	}

	if strings.HasPrefix(rep, "m ") {
		fields := strings.Fields(strings.TrimSpace(rep[2:]))
		if len(fields) < 1 || len(fields) > 2 {
			return false
		}
		days := strings.Split(fields[0], ",")
		for _, d := range days {
			d = strings.TrimSpace(d)
			if d == "" {
				return false
			}
			if strings.HasPrefix(d, "-") {
				if d != "-1" && d != "-2" {
					return false
				}
				continue
			}
			if _, err := strconv.Atoi(d); err != nil {
				return false
			}
		}
		if len(fields) == 2 {
			months := strings.Split(fields[1], ",")
			for _, m := range months {
				m = strings.TrimSpace(m)
				if m == "" {
					return false
				}
				n, err := strconv.Atoi(m)
				if err != nil || n < 1 || n > 12 {
					return false
				}
			}
		}
		return true
	}
	return false
}

func writeError(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(data)
}

func TaskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req addTaskReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, errInvalidJSON)
			return
		}

		nowStr := r.URL.Query().Get("now")
		var now time.Time
		if nowStr != "" {
			var errNow error
			now, errNow = time.Parse(dateFormat, nowStr)
			if errNow != nil {
				now = time.Now()
			}
		} else {
			now = time.Now()
		}
		todayStr := now.Format(dateFormat)

		date, err := parseDate(req.Date, now)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		title := strings.TrimSpace(req.Title)
		if title == "" {
			writeError(w, "Не указан заголовок задачи")
			return
		}

		repeat := strings.TrimSpace(req.Repeat)
		if !validRepeat(repeat) {
			writeError(w, "Правило повторения указано в неправильном формате")
			return
		}

		if date < todayStr && repeat == "" {
			date = todayStr
		}

		if date < todayStr && repeat != "" {
			next, errNext := NextDate(todayStr, date, repeat)
			if errNext != nil || next == "" {
				date = todayStr
			} else {
				date = next
			}
		}

		t := &db.Task{
			Date:    date,
			Title:   title,
			Comment: strings.TrimSpace(req.Comment),
			Repeat:  repeat,
		}

		id, err := db.AddTask(t)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"id": id})

	case http.MethodGet:
		id := r.URL.Query().Get("id")
		if id == "" {
			writeError(w, errMissingID)
			return
		}
		t, err := db.GetTask(id)
		if err != nil {
			// Если задача не найдена, отдаем кастомный текст "Задача не найдена"
			writeError(w, "Задача не найдена")
			return
		}
		writeJSON(w, http.StatusOK, t)

	case http.MethodPut:
		var t db.Task
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeError(w, errInvalidJSON)
			return
		}
		if t.ID == "" {
			writeError(w, errMissingID)
			return
		}

		nowStr := r.URL.Query().Get("now")
		var now time.Time
		if nowStr != "" {
			var errNow error
			now, errNow = time.Parse(dateFormat, nowStr)
			if errNow != nil {
				now = time.Now()
			}
		} else {
			now = time.Now()
		}
		todayStr := now.Format(dateFormat)

		date, err := parseDate(t.Date, now)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		if strings.TrimSpace(t.Title) == "" {
			writeError(w, "Не указан заголовок задачи")
			return
		}

		t.Repeat = strings.TrimSpace(t.Repeat)
		if !validRepeat(t.Repeat) {
			writeError(w, "Правило повторения указано в неправильном формате")
			return
		}

		// Корректировка даты в прошлом для PUT-запроса
		if date < todayStr && t.Repeat == "" {
			date = todayStr
		}

		if date < todayStr && t.Repeat != "" {
			next, errNext := NextDate(todayStr, date, t.Repeat)
			if errNext != nil || next == "" {
				date = todayStr
			} else {
				date = next
			}
		}

		t.Date = date
		if err := db.UpdateTask(&t); err != nil {
			writeError(w, err.Error())
			return
		}
		// Возвращаем пустой JSON-объект в случае успеха
		writeJSON(w, http.StatusOK, map[string]any{})

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if id == "" {
			writeError(w, errMissingID)
			return
		}
		if err := db.DeleteTask(id); err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{})

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
