package store

import (
	"sync"
	"github.com/Edx0n/trip-budget-app/internal/models"
)

var (
	Expenses = []models.Expense{
		{ID: "1", Payer: "Alice", Amount: 150.0, Category: "Food"},
		{ID: "2", Payer: "Bob", Amount: 200.0, Category: "Transport"},
	}
	Mu sync.RWMutex
)