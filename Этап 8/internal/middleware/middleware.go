package middleware

import (
	"log"
	"net/http"
	"time"
)

// loggingResponseWriter нужен для перехвата статус-кода
type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

// Logging логирует все входящие запросы
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		lrw := &loggingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		
		next.ServeHTTP(lrw, r)
		
		log.Printf("[%s] %s (Статус: %d, Время: %v)", r.Method, r.URL.Path, lrw.statusCode, time.Since(start))
	})
}

// Recover перехватывает паники, чтобы сервер не падал
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("КРИТИЧЕСКАЯ ОШИБКА (ПАНИКА): %v", err)
				http.Error(w, "500 Внутренняя ошибка сервера", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}