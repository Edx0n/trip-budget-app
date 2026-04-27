package handlers

import (
	"net/http"
	"github.com/Edx0n/trip-budget-app/internal/models"
	"github.com/Edx0n/trip-budget-app/internal/store"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func ListExpenses(c echo.Context) error {
	store.Mu.RLock()
	defer store.Mu.RUnlock()
	return c.JSON(http.StatusOK, store.Expenses)
}

func CreateExpense(c echo.Context) error {
	exp := new(models.Expense)
	if err := c.Bind(exp); err != nil || exp.Payer == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid input")
	}
	exp.ID = uuid.New().String()
	store.Mu.Lock()
	store.Expenses = append(store.Expenses, *exp)
	store.Mu.Unlock()
	return c.JSON(http.StatusCreated, exp)
}

func GetSummary(c echo.Context) error {
	store.Mu.RLock()
	defer store.Mu.RUnlock()
	var total float64
	perPerson := make(map[string]float64)
	for _, e := range store.Expenses {
		total += e.Amount
		perPerson[e.Payer] += e.Amount
	}
	return c.JSON(http.StatusOK, models.Summary{TotalSpent: total, PerPerson: perPerson})
}