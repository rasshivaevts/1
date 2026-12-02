package main

import (
   "database/sql"
   "html/template"
   "log"
   "net/http"
   "os"

   _ "modernc.org/sqlite"

   "expenses/internal/config" // <--- ДОБАВЛЕНО
   "expenses/internal/handlers"
   "expenses/internal/middleware"
   "expenses/internal/repository"
)

func main() {
   // 1. Загружаем конфигурацию из .env
   cfg := config.Load()

   // 2. Подключаем базу данных SQLite
   db, err := sql.Open("sqlite", cfg.DBPath) // <--- Используем настройку
   if err != nil {
      log.Fatal("Ошибка открытия БД:", err)
   }
   defer db.Close()

   // 3. Применяем миграцию
   migration, err := os.ReadFile("migrations/001_init.sql")
   if err != nil {
      log.Fatal("Ошибка чтения файла миграции:", err)
   }
   if _, err := db.Exec(string(migration)); err != nil {
      log.Fatal("Ошибка применения миграции:", err)
   }

   // 4. Инициализируем репозитории
   expenseRepo := repository.NewExpenseRepository(db)
   userRepo := repository.NewUserRepository(db)
   statsRepo := repository.NewStatsRepository(db)

   // 5. Инициализируем обработчики и шаблоны
   tmpl := template.Must(template.ParseGlob("web/templates/*.html"))
   
   expH := handlers.NewExpenseHandler(tmpl, expenseRepo)
   authH := handlers.NewAuthHandler(tmpl, userRepo)
   statsH := handlers.NewStatsHandler(statsRepo, tmpl)

   // 6. Настраиваем маршруты
   mux := http.NewServeMux()

   // --- Открытые маршруты ---
   mux.HandleFunc("GET /login", authH.LoginPage)
   mux.HandleFunc("POST /login", authH.Login)
   mux.HandleFunc("GET /register", authH.RegisterPage)
   mux.HandleFunc("POST /register", authH.Register)
   mux.HandleFunc("GET /logout", authH.Logout)

   // --- Защищенные маршруты ---
   mux.HandleFunc("/expenses", authH.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
      switch r.Method {
      case http.MethodGet:
         expH.List(w, r)
      case http.MethodPost:
         expH.Create(w, r)
      default:
         w.WriteHeader(http.StatusMethodNotAllowed)
      }
   }))

   mux.HandleFunc("GET /expenses/new", authH.RequireAuth(expH.NewForm))
   mux.HandleFunc("GET /expenses/export", authH.RequireAuth(expH.ExportCSV)) // <--- ДОБАВЛЕНО
   mux.HandleFunc("GET /expenses/{id}/edit", authH.RequireAuth(expH.EditForm))
   mux.HandleFunc("POST /expenses/{id}/edit", authH.RequireAuth(expH.Update))
   mux.HandleFunc("POST /expenses/{id}/delete", authH.RequireAuth(expH.Delete))

   mux.HandleFunc("GET /stats", authH.RequireAuth(statsH.StatsPage))
   mux.HandleFunc("GET /api/stats/by-category", authH.RequireAuth(statsH.APIByCategory))
   mux.HandleFunc("GET /api/stats/by-month", authH.RequireAuth(statsH.APIByMonth))

   // Главная страница
   mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
      if r.URL.Path != "/" {
         // Кастомная 404 ошибка
         w.WriteHeader(http.StatusNotFound)
         tmpl.ExecuteTemplate(w, "layout", map[string]any{
            "IsError": true,
            "Code":    404,
            "Message": "Запрашиваемая страница не найдена.",
         })
         return
      }
      http.Redirect(w, r, "/expenses", http.StatusSeeOther)
   })

   // Статика
   fs := http.FileServer(http.Dir("web/static"))
   mux.Handle("/static/", http.StripPrefix("/static/", fs))

   // 7. Middleware
   handler := middleware.Recover(middleware.Logging(mux))

   // 8. Запуск сервера
   log.Printf("Сервер успешно запущен на %s!", cfg.Port)
   log.Printf("Главная страница: http://localhost%s/expenses", cfg.Port)
   log.Fatal(http.ListenAndServe(cfg.Port, handler))
}