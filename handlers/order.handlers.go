package handlers

import (
	"fmt"

	"github.com/Ej0416/LearnGo/models"
	"github.com/Ej0416/LearnGo/services"
)

type OrderHandler struct {
	service services.OrderService
}

func NewOrderHandler(service services.OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

func (oh *OrderHandler) HandleCreateOrder(order models.Order) error {
	err := oh.service.CreateOrder(order)
	if err != nil {
		fmt.Println("Error: ", err)
		return err
	}

	fmt.Println("Order Created: ", order.ID)
	return nil
}

func (oh *OrderHandler) HandleAddProduct(orderID string, product models.Product) error {
	err := oh.service.AddProduct(orderID, product)
	if err != nil {
		fmt.Println("Error: ", err)
		return err
	}

	fmt.Println("Product Added to order: ", product.ID, orderID)
	return nil
}

func (oh *OrderHandler) HandleRemoveProduct(orderID, productID string) error {
	err := oh.service.RemoveProduct(orderID, productID)
	if err != nil {
		fmt.Println("Error: ", err)
		return err
	}

	fmt.Println("Product Remove from order: ", orderID, productID)
	return nil
}

func (oh *OrderHandler) HandleCalculateTotal(orderID string) error {
	total, err := oh.service.CalculateTotal(orderID)
	if err != nil {
		fmt.Println("Error: ", err)
		return err
	}
	fmt.Println("Order Total is: ", total)
	return nil
}

func (oh *OrderHandler) HandleCompleteOrder(orderID string) error {
	err := oh.service.CompleteOrder(orderID)
	if err != nil {
		fmt.Println("Error: ", err)
		return err
	}

	fmt.Println("Order Complete: ", orderID)
	return nil
}
