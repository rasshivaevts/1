package handlers

import (
    "database/sql"
    "encoding/csv"
    "errors"
    "fmt"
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

// List отображает список трат текущего пользователя с учетом фильтров
func (h *ExpenseHandler) List(w http.ResponseWriter, r *http.Request) {
    // Безопасно достаем userID из контекста
    userID, ok := r.Context().Value("userID").(int)
    if !ok {
        fmt.Println("[LIST ERROR] Не удалось получить userID из контекста!")
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    // --- ОТЛАДКА ---
    fmt.Printf("\n[LIST] Ищем траты для userID: %d\n", userID)
    // --------------

    catStr := r.URL.Query().Get("category")
    fromDate := r.URL.Query().Get("from")
    toDate := r.URL.Query().Get("to")
    catID, _ := strconv.Atoi(catStr)

    expenses, err := h.repo.GetAllWithFilters(userID, catID, fromDate, toDate)
    if err != nil {
        http.Error(w, "Ошибка БД: "+err.Error(), http.StatusInternalServerError)
        return
    }

    // --- ОТЛАДКА ---
    fmt.Printf("[LIST] Найдено трат в БД: %d\n", len(expenses))
    for _, e := range expenses {
        fmt.Printf("  -> ID: %d, Сумма: %.2f, UserID в БД: %d\n", e.ID, e.Amount, e.UserID)
    }
    // --------------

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
        http.Error(w, "Ошибка шаблона: "+err.Error(), http.StatusInternalServerError)
    }
}

// NewForm отображает форму добавления траты
func (h *ExpenseHandler) NewForm(w http.ResponseWriter, r *http.Request) {
    categories, _ := h.repo.GetAllCategories()

    data := map[string]any{
        "IsForm":     true,
        "Expense":    &models.Expense{}, // Пустая структура, чтобы шаблон не падал
        "Categories": categories,
    }

    if err := h.tmpl.ExecuteTemplate(w, "layout", data); err != nil {
        http.Error(w, "Ошибка шаблона: "+err.Error(), http.StatusInternalServerError)
    }
}

// Create сохраняет новую трату (с валидацией - Этап 7)
func (h *ExpenseHandler) Create(w http.ResponseWriter, r *http.Request) {
    // Безопасно достаем userID
    userID, ok := r.Context().Value("userID").(int)
    if !ok {
        fmt.Println("[CREATE ERROR] Не удалось получить userID из контекста!")
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    // --- ОТЛАДКА ---
    fmt.Printf("\n[CREATE] Начинаем создание траты для userID: %d\n", userID)
    // --------------

    if err := r.ParseForm(); err != nil {
        http.Error(w, "Ошибка парсинга формы", http.StatusBadRequest)
        return
    }

    amountStr := r.FormValue("amount")
    desc := strings.TrimSpace(r.FormValue("description"))
    dateStr := r.FormValue("date")
    catID, _ := strconv.Atoi(r.FormValue("category_id"))

    // Валидация данных на сервере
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
        fmt.Printf("[CREATE] Ошибка валидации: %s\n", errMsg)
        categories, _ := h.repo.GetAllCategories()
        data := map[string]any{
            "IsForm": true,
            "Expense": &models.Expense{
                Amount:      amount,
                Description: desc,
                Date:        dateParsed,
                CategoryID:  catID,
            },
            "Categories": categories,
            "Error":      errMsg,
        }
        w.WriteHeader(http.StatusUnprocessableEntity)
        h.tmpl.ExecuteTemplate(w, "layout", data)
        return
    }

    // Если ошибок нет - сохраняем
    expense := models.Expense{
        Amount:      amount,
        Description: desc,
        Date:        dateParsed,
        CategoryID:  catID,
        UserID:      userID,
    }

    // --- ОТЛАДКА ПЕРЕД СОХРАНЕНИЕМ ---
    fmt.Printf("[CREATE] Отправляем в репозиторий: userID=%d, Сумма=%.2f\n", expense.UserID, expense.Amount)
    
    id, err := h.repo.Create(&expense)
    if err != nil {
        fmt.Printf("[CREATE] КРИТИЧЕСКАЯ ОШИБКА SQL: %v\n", err)
        http.Error(w, "Ошибка сохранения в БД: "+err.Error(), http.StatusInternalServerError)
        return
    }

    // --- ОТЛАДКА ---
    fmt.Printf("[CREATE] Успех! Создана трата с ID=%d\n", id)
    // --------------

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

    data := map[string]any{
        "IsForm":     true,
        "Expense":    expense,
        "Categories": categories,
    }

    if err := h.tmpl.ExecuteTemplate(w, "layout", data); err != nil {
        http.Error(w, "Ошибка шаблона: "+err.Error(), http.StatusInternalServerError)
    }
}

// Update сохраняет изменения (с валидацией - Этап 7)
func (h *ExpenseHandler) Update(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value("userID").(int)

    id, err := strconv.Atoi(r.PathValue("id"))
    if err != nil {
        http.NotFound(w, r)
        return
    }

    if err := r.ParseForm(); err != nil {
        http.Error(w, "Ошибка парсинга формы", http.StatusBadRequest)
        return
    }

    amountStr := r.FormValue("amount")
    desc := strings.TrimSpace(r.FormValue("description"))
    dateStr := r.FormValue("date")
    catID, _ := strconv.Atoi(r.FormValue("category_id"))

    // Валидация данных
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

    // При ошибке - возвращаем форму
    if errMsg != "" {
        categories, _ := h.repo.GetAllCategories()
        data := map[string]any{
            "IsForm": true,
            "Expense": &models.Expense{
                ID:          id,
                Amount:      amount,
                Description: desc,
                Date:        dateParsed,
                CategoryID:  catID,
            },
            "Categories": categories,
            "Error":      errMsg,
        }
        w.WriteHeader(http.StatusUnprocessableEntity)
        h.tmpl.ExecuteTemplate(w, "layout", data)
        return
    }

    // Если всё в порядке - обновляем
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

// ExportCSV выгружает траты текущего пользователя в формате CSV (Этап 8)
func (h *ExpenseHandler) ExportCSV(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value("userID").(int)

    expenses, err := h.repo.GetAllForExport(userID)
    if err != nil {
        http.Error(w, "Ошибка БД: "+err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "text/csv; charset=utf-8")
    w.Header().Set("Content-Disposition", "attachment; filename=expenses.csv")
    w.Write([]byte{0xEF, 0xBB, 0xBF})

    writer := csv.NewWriter(w)
    defer writer.Flush()

    writer.Write([]string{"ID", "Дата", "Категория", "Описание", "Сумма"})

    for _, e := range expenses {
        writer.Write([]string{
            fmt.Sprintf("%d", e.ID),
            e.Date.Format("2006-01-02"),
            e.Description,
            e.CategoryName,
            fmt.Sprintf("%.2f", e.Amount),
        })
    }
}