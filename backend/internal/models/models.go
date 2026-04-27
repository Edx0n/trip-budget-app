package models

type Expense struct {
	ID       string  `json:"id"`
	Payer    string  `json:"payer"`
	Amount   float64 `json:"amount"`
	Category string  `json:"category"`
}

type Summary struct {
	TotalSpent float64            `json:"total_spent"`
	PerPerson  map[string]float64 `json:"per_person"`
}