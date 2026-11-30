package middleware

import (
	"fmt"
	"html/template"
	"net/http"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		fmt.Printf("[LOG] %s %s | Статус: %d | Время: %v\n", r.Method, r.URL.Path, rec.status, time.Since(start))
	})
}

func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				fmt.Printf("[PANIC RECOVERED] Ошибка: %v\n", err)

				w.WriteHeader(http.StatusInternalServerError)
				tmpl, parseErr := template.ParseFiles("web/templates/layout.html", "web/templates/500.html")
				if parseErr == nil {
					tmpl.ExecuteTemplate(w, "layout", nil)
				} else {
					http.Error(w, "500 - Внутренняя ошибка сервера", http.StatusInternalServerError)
				}
			}
		}()

		next.ServeHTTP(w, r)
	})
}
