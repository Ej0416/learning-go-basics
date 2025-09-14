package main

import (
	"fmt"

	"github.com/Ej0416/LearnGo/handlers"
	"github.com/Ej0416/LearnGo/models"
	"github.com/Ej0416/LearnGo/services"
)

func main() {
	// Create a service
	service := services.NewSimpleOrderService()

	// Create a handler that uses the service
	orderHandler := handlers.NewOrderHandler(service)

	// Make a sample customer and product
	customer := models.Customer{ID: "c1", Name: "Alice", Email: "alice@example.com"}
	product1 := models.Product{ID: "p1", Name: "Laptop", Price: 1500, Stock: 10}
	product2 := models.Product{ID: "p2", Name: "Mouse", Price: 25, Stock: 50}

	// Create a new order
	order := models.Order{
		ID:       "o1",
		Customer: customer,
		Products:  []models.Product{},
		Status:   models.Pending,
	}

	// Handle: Create order
	orderHandler.HandleCreateOrder(order)

	// Handle: Add products
	orderHandler.HandleAddProduct("o1", product1)
	orderHandler.HandleAddProduct("o1", product2)

	// Handle: Calculate total
	orderHandler.HandleCalculateTotal("o1")

	// Handle: Complete order
	orderHandler.HandleCompleteOrder("o1")

	fmt.Println("\n--- Done running order flow ---")
}
