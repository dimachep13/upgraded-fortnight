package main

import (
	"fmt"
	"net/http"

	"budget-tracker/internal/handlers"
	"budget-tracker/internal/middleware"
	"budget-tracker/internal/models"
)

func main() {

	repo, err := models.NewExpenseRepository("expenses.db")
	if err != nil {
		fmt.Println("Ошибка подключения к базе данных:", err)
		return
	}
	defer repo.DB.Close()

	handlers.Repo = repo

	mux := http.NewServeMux()


	mux.HandleFunc("/", handlers.ListHandler)
	mux.HandleFunc("/add", handlers.FormHandler)
	mux.HandleFunc("/save", handlers.SaveHandler)
	mux.HandleFunc("/edit", handlers.EditFormHandler)
	mux.HandleFunc("/update", handlers.UpdateHandler)
	mux.HandleFunc("/delete", handlers.DeleteHandler)

	mux.HandleFunc("/stats", handlers.StatsPageHandler)
	mux.HandleFunc("/api/stats/by-category", handlers.ApiStatsByCategoryHandler)
	mux.HandleFunc("/api/stats/by-month", handlers.ApiStatsByMonthHandler)

	mux.HandleFunc("/panic", handlers.PanicHandler)

	handler := middleware.LoggingMiddleware(middleware.RecoverMiddleware(mux))

	fmt.Println("=== Сервер успешно запущен на http://localhost:8080 ===")

	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
	}
}
