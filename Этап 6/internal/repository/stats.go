package repository

import (
	"database/sql"
)

type CategoryStat struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
}

type MonthStat struct {
	Month string  `json:"month"`
	Total float64 `json:"total"`
}

type StatsRepository struct {
	db *sql.DB
}

func NewStatsRepository(db *sql.DB) *StatsRepository {
	return &StatsRepository{db: db}
}

// Сумма по категориям для конкретного пользователя (с учетом фильтра дат)
func (r *StatsRepository) SumByCategory(userID int, from, to string) ([]CategoryStat, error) {
	query := `
		SELECT COALESCE(c.name, 'Без категории') AS category, SUM(e.amount) AS total
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE e.user_id = ?`
	args := []interface{}{userID}

	if from != "" {
		query += " AND e.date >= ?"
		args = append(args, from)
	}
	if to != "" {
		query += " AND e.date <= ?"
		args = append(args, to)
	}
	query += " GROUP BY c.id, c.name ORDER BY total DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []CategoryStat
	for rows.Next() {
		var s CategoryStat
		if err := rows.Scan(&s.Category, &s.Total); err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, rows.Err()
}

// Сумма по месяцам за год
func (r *StatsRepository) SumByMonth(userID int, year string) ([]MonthStat, error) {
	query := `
		SELECT strftime('%Y-%m', date) AS month, SUM(amount) AS total
		FROM expenses
		WHERE user_id = ? AND strftime('%Y', date) = ?
		GROUP BY month
		ORDER BY month`

	rows, err := r.db.Query(query, userID, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []MonthStat
	for rows.Next() {
		var s MonthStat
		if err := rows.Scan(&s.Month, &s.Total); err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, rows.Err()
}