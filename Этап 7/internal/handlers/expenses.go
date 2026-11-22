package handlers

import (
    "database/sql"
    "errors"
    "html/template"
    "net/http"
    "strconv"
    "strings"
    "time"

    "expenses/internal/models"
    "expenses/internal/repository"
)

type ExpenseHandler struct {
    tmpl *template.Template
    repo *repository.ExpenseRepository
}

func NewExpenseHandler(tmpl *template.Template, repo *repository.ExpenseRepository) *ExpenseHandler {
    return &ExpenseHandler{
        tmpl: tmpl,
        repo: repo,
    }
}

// ExpenseFormData используется для передачи данных в форму (включая ошибки валидации)
type ExpenseFormData struct {
    IsForm     bool
    Expense    *models.Expense
    Categories []models.Category
    Error      string
}

// List отображает список трат текущего пользователя с учетом фильтров
func (h *ExpenseHandler) List(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value("userID").(int)

    catStr := r.URL.Query().Get("category")
    fromDate := r.URL.Query().Get("from")
    toDate := r.URL.Query().Get("to")
    catID, _ := strconv.Atoi(catStr)

    expenses, err := h.repo.GetAllWithFilters(userID, catID, fromDate, toDate)
    if err != nil {
        http.Error(w, "Ошибка БД: "+err.Error(), http.StatusInternalServerError)
        return
    }

    categories, _ := h.repo.GetAllCategories()

    data := map[string]any{
        "IsForm":      false,
        "Expenses":    expenses,
        "Categories":  categories,
        "SelectedCat": catID,
        "FromDate":    fromDate,
        "ToDate":      toDate,
    }

    if err := h.tmpl.ExecuteTemplate(w, "layout", data); err != nil {
        http.Error(w, "template error", http.StatusInternalServerError)
    }
}

// NewForm отображает форму добавления траты
func (h *ExpenseHandler) NewForm(w http.ResponseWriter, r *http.Request) {
    categories, _ := h.repo.GetAllCategories()
    data := ExpenseFormData{
        IsForm:     true,
        Expense:    &models.Expense{}, // Пустая структура, чтобы шаблон не падал
        Categories: categories,
    }
    if err := h.tmpl.ExecuteTemplate(w, "layout", data); err != nil {
        http.Error(w, "template error", http.StatusInternalServerError)
    }
}

// Create сохраняет новую трату (с валидацией)
func (h *ExpenseHandler) Create(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value("userID").(int)

    if err := r.ParseForm(); err != nil {
        http.Error(w, "bad form", http.StatusBadRequest)
        return
    }

    amountStr := r.FormValue("amount")
    desc := strings.TrimSpace(r.FormValue("description"))
    dateStr := r.FormValue("date")
    catID, _ := strconv.Atoi(r.FormValue("category_id"))

    // Валидация
    var errMsg string
    amount, err := strconv.ParseFloat(amountStr, 64)
    if err != nil || amount <= 0 {
        errMsg = "Сумма должна быть положительным числом."
    }

    if desc == "" {
        errMsg = "Описание не может быть пустым."
    }

    dateParsed, err := time.Parse("2006-01-02", dateStr)
    if err != nil {
        errMsg = "Неверный формат даты. Выберите дату из календаря."
    }

    // Если есть ошибка - возвращаем форму с введенными данными и текстом ошибки
    if errMsg != "" {
        categories, _ := h.repo.GetAllCategories()
        data := ExpenseFormData{
            IsForm: true,
            Expense: &models.Expense{
                Amount:      amount,
                Description: desc,
                Date:        dateParsed,
                CategoryID:  catID,
            },
            Categories: categories,
            Error:      errMsg,
        }
        w.WriteHeader(http.StatusUnprocessableEntity) // 422
        h.tmpl.ExecuteTemplate(w, "layout", data)
        return
    }

    expense := models.Expense{
        Amount:      amount,
        Description: desc,
        Date:        dateParsed,
        CategoryID:  catID,
        UserID:      userID,
    }

    _, err = h.repo.Create(&expense)
    if err != nil {
        http.Error(w, "Ошибка сохранения: "+err.Error(), http.StatusInternalServerError)
        return
    }

    http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// EditForm отображает форму редактирования
func (h *ExpenseHandler) EditForm(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value("userID").(int)

    id, err := strconv.Atoi(r.PathValue("id"))
    if err != nil {
        http.NotFound(w, r)
        return
    }

    expense, err := h.repo.GetByID(id, userID)
    if errors.Is(err, sql.ErrNoRows) {
        http.NotFound(w, r)
        return
    }
    if err != nil {
        http.Error(w, "Ошибка БД", http.StatusInternalServerError)
        return
    }

    categories, _ := h.repo.GetAllCategories()

    data := ExpenseFormData{
        IsForm:     true,
        Expense:    expense,
        Categories: categories,
    }

    if err := h.tmpl.ExecuteTemplate(w, "layout", data); err != nil {
        http.Error(w, "template error", http.StatusInternalServerError)
    }
}

// Update сохраняет изменения (с валидацией)
func (h *ExpenseHandler) Update(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value("userID").(int)

    id, err := strconv.Atoi(r.PathValue("id"))
    if err != nil {
        http.NotFound(w, r)
        return
    }

    if err := r.ParseForm(); err != nil {
        http.Error(w, "bad form", http.StatusBadRequest)
        return
    }

    amountStr := r.FormValue("amount")
    desc := strings.TrimSpace(r.FormValue("description"))
    dateStr := r.FormValue("date")
    catID, _ := strconv.Atoi(r.FormValue("category_id"))

    // Валидация
    var errMsg string
    amount, err := strconv.ParseFloat(amountStr, 64)
    if err != nil || amount <= 0 {
        errMsg = "Сумма должна быть положительным числом."
    }

    if desc == "" {
        errMsg = "Описание не может быть пустым."
    }

    dateParsed, err := time.Parse("2006-01-02", dateStr)
    if err != nil {
        errMsg = "Неверный формат даты. Выберите дату из календаря."
    }

    // Если есть ошибка - возвращаем форму
    if errMsg != "" {
        categories, _ := h.repo.GetAllCategories()
        data := ExpenseFormData{
            IsForm: true,
            Expense: &models.Expense{
                ID:          id,
                Amount:      amount,
                Description: desc,
                Date:        dateParsed,
                CategoryID:  catID,
            },
            Categories: categories,
            Error:      errMsg,
        }
        w.WriteHeader(http.StatusUnprocessableEntity) // 422
        h.tmpl.ExecuteTemplate(w, "layout", data)
        return
    }

    expense := models.Expense{
        ID:          id,
        Amount:      amount,
        Description: desc,
        Date:        dateParsed,
        CategoryID:  catID,
        UserID:      userID,
    }

    if err := h.repo.Update(&expense); err != nil {
        http.Error(w, "Ошибка обновления: "+err.Error(), http.StatusInternalServerError)
        return
    }

    http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// Delete удаляет трату
func (h *ExpenseHandler) Delete(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value("userID").(int)

    id, err := strconv.Atoi(r.PathValue("id"))
    if err != nil {
        http.NotFound(w, r)
        return
    }

    if err := h.repo.Delete(id, userID); err != nil {
        http.Error(w, "Ошибка удаления: "+err.Error(), http.StatusInternalServerError)
        return
    }

    http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}