package handlers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"budget-tracker/internal/models"
)

var Repo *models.ExpenseRepository

type ListPageData struct {
	Expenses   []models.Expense
	Categories []models.Category
}

type FormPageData struct {
	Expense    models.Expense
	Categories []models.Category
	ErrorMsg   string
	IsEdit     bool
}

func ListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Только GET", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		tmpl, _ := template.ParseFiles("web/templates/layout.html", "web/templates/404.html")
		tmpl.ExecuteTemplate(w, "layout", nil)
		return
	}

	catParam := r.URL.Query().Get("category")
	fromParam := r.URL.Query().Get("from")
	toParam := r.URL.Query().Get("to")

	expenses, err := Repo.GetFiltered(catParam, fromParam, toParam)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	categories, err := Repo.GetCategories()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	tmpl, _ := template.ParseFiles("web/templates/layout.html", "web/templates/list.html")
	tmpl.ExecuteTemplate(w, "layout", ListPageData{
		Expenses:   expenses,
		Categories: categories,
	})
}

func FormHandler(w http.ResponseWriter, r *http.Request) {
	categories, _ := Repo.GetCategories()
	tmpl, _ := template.ParseFiles("web/templates/layout.html", "web/templates/form.html")
	tmpl.ExecuteTemplate(w, "layout", FormPageData{
		Categories: categories,
		IsEdit:     false,
	})
}

func SaveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Только POST", http.StatusMethodNotAllowed)
		return
	}

	r.ParseForm()
	description := strings.TrimSpace(r.FormValue("description"))
	amountStr := r.FormValue("amount")
	date := r.FormValue("date")
	categoryStr := r.FormValue("category_id")

	amount, err := strconv.ParseFloat(amountStr, 64)
	categoryID, _ := strconv.Atoi(categoryStr)

	newExpense := models.Expense{
		Amount:      amount,
		Description: description,
		Date:        date,
		CategoryID:  categoryID,
	}

	var validationErr string
	if description == "" {
		validationErr = "Описание траты не может быть пустым!"
	} else if err != nil || amount <= 0 {
		validationErr = "Сумма должна быть положительным числом больше нуля!"
	} else if _, dateErr := time.Parse("2006-01-02", date); dateErr != nil {
		validationErr = "Некорректный формат даты!"
	}

	if validationErr != "" {
		categories, _ := Repo.GetCategories()
		tmpl, _ := template.ParseFiles("web/templates/layout.html", "web/templates/form.html")
		tmpl.ExecuteTemplate(w, "layout", FormPageData{
			Expense:    newExpense,
			Categories: categories,
			ErrorMsg:   validationErr,
			IsEdit:     false,
		})
		return
	}

	Repo.Create(newExpense)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func EditFormHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	expense, err := Repo.GetByID(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		tmpl, _ := template.ParseFiles("web/templates/layout.html", "web/templates/404.html")
		tmpl.ExecuteTemplate(w, "layout", nil)
		return
	}

	categories, _ := Repo.GetCategories()
	tmpl, _ := template.ParseFiles("web/templates/layout.html", "web/templates/form.html")
	tmpl.ExecuteTemplate(w, "layout", FormPageData{
		Expense:    expense,
		Categories: categories,
		IsEdit:     true,
	})
}

func UpdateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Только POST", http.StatusMethodNotAllowed)
		return
	}

	r.ParseForm()
	id, _ := strconv.Atoi(r.FormValue("id"))
	description := strings.TrimSpace(r.FormValue("description"))
	amount, err := strconv.ParseFloat(r.FormValue("amount"), 64)
	date := r.FormValue("date")
	categoryID, _ := strconv.Atoi(r.FormValue("category_id"))

	updatedExpense := models.Expense{
		ID:          id,
		Amount:      amount,
		Description: description,
		Date:        date,
		CategoryID:  categoryID,
	}

	var validationErr string
	if description == "" {
		validationErr = "Описание траты не может быть пустым!"
	} else if err != nil || amount <= 0 {
		validationErr = "Сумма должна быть положительным числом больше нуля!"
	} else if _, dateErr := time.Parse("2006-01-02", date); dateErr != nil {
		validationErr = "Некорректный формат даты!"
	}

	if validationErr != "" {
		categories, _ := Repo.GetCategories()
		tmpl, _ := template.ParseFiles("web/templates/layout.html", "web/templates/form.html")
		tmpl.ExecuteTemplate(w, "layout", FormPageData{
			Expense:    updatedExpense,
			Categories: categories,
			ErrorMsg:   validationErr,
			IsEdit:     true,
		})
		return
	}

	Repo.Update(updatedExpense)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func DeleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Удалять можно только POST-запросом!", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(r.FormValue("id"))
	if err == nil {
		Repo.Delete(id)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func StatsPageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Только GET", http.StatusMethodNotAllowed)
		return
	}

	tmpl, err := template.ParseFiles("web/templates/layout.html", "web/templates/stats.html")
	if err != nil {
		http.Error(w, "Ошибка шаблона: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.ExecuteTemplate(w, "layout", nil)
}

func ApiStatsByCategoryHandler(w http.ResponseWriter, r *http.Request) {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	stats, err := Repo.GetStatsByCategory(from, to)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func ApiStatsByMonthHandler(w http.ResponseWriter, r *http.Request) {
	year := r.URL.Query().Get("year")

	stats, err := Repo.GetStatsByMonth(year)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func PanicHandler(w http.ResponseWriter, r *http.Request) {
	panic("Тестовая паника на сервере!")
}
