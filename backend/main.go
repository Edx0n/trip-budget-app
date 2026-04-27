package main

import (
	"net/http"
	"os"

	"github.com/Edx0n/trip-budget-app/internal/handlers"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.GET("/expenses", handlers.ListExpenses)
	e.POST("/expenses", handlers.CreateExpense)
	e.GET("/summary", handlers.GetSummary)

	port := os.Getenv("PORT")
	if port == "" { port = "8080" }
	e.Logger.Fatal(e.Start(":" + port))
}