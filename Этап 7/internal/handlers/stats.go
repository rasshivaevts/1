package handlers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"time"

	"expenses/internal/repository"
)

type StatsHandler struct {
	statsRepo *repository.StatsRepository
	tmpl      *template.Template
}

// Конструктор теперь принимает шаблоны, чтобы рендерить HTML страницу
func NewStatsHandler(sr *repository.StatsRepository, tmpl *template.Template) *StatsHandler {
	return &StatsHandler{
		statsRepo: sr,
		tmpl:      tmpl,
	}
}

// Отдача JSON для графика по категориям
func (h *StatsHandler) APIByCategory(w http.ResponseWriter, r *http.Request) {
	// Достаем userID из контекста (должно быть добавлено в RequireAuth)
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	data, err := h.statsRepo.SumByCategory(userID, from, to)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if data == nil {
		data = []repository.CategoryStat{} // отдаем пустой массив, а не null
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// Отдача JSON для графика по месяцам
func (h *StatsHandler) APIByMonth(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	year := r.URL.Query().Get("year")
	if year == "" {
		year = time.Now().Format("2006")
	}

	data, err := h.statsRepo.SumByMonth(userID, year)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if data == nil {
		data = []repository.MonthStat{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// Рендер HTML страницы со статистикой
func (h *StatsHandler) StatsPage(w http.ResponseWriter, r *http.Request) {
	// Передаем флаг IsStats, чтобы layout.html показал блок stats_content
	data := map[string]interface{}{
		"IsStats": true,
	}
	
	// Обращаемся к layout.html, так как это наша главная обертка
	err := h.tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		http.Error(w, "Ошибка рендера шаблона: "+err.Error(), http.StatusInternalServerError)
	}
}