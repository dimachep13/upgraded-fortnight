package models

type Category struct {
	ID   int
	Name string
}

type Expense struct {
	ID           int
	Amount       float64
	Description  string
	Date         string
	CategoryID   int
	CategoryName string
}

type CategoryStat struct {
	CategoryName string  `json:"category_name"`
	TotalAmount  float64 `json:"total_amount"`
}

type MonthStat struct {
	Month       string  `json:"month"`
	TotalAmount float64 `json:"total_amount"`
}
