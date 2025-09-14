package services

import (
	"errors"

	"github.com/Ej0416/LearnGo/models"
)

// define the interface
type OrderService interface {
	CreateOrder(order models.Order) error
	AddProduct(orderID string, product models.Product) error
	RemoveProduct(orderID, productID string) error
	CalculateTotal(orderID string) (float64, error)
	CompleteOrder(orderID string) error
}

// implement the interface
type SimpleOrderService struct {
	orders map[string]models.Order
}

// constructor for the interface
func NewSimpleOrderService() *SimpleOrderService {
	return &SimpleOrderService{
		orders: make(map[string]models.Order),
	}
}

func (s *SimpleOrderService) CreateOrder(order models.Order) error {
	_, exists := s.orders[order.ID]
	if exists {
		return errors.New("order already exist")
	}

	s.orders[order.ID] = order
	return nil
}

func (s *SimpleOrderService) AddProduct(orderID string, product models.Product) error {
	order, exists := s.orders[orderID]
	if !exists {
		return errors.New("order not found")
	}
	order.Products = append(order.Products, product)
	s.orders[orderID] = order
	return nil
}

func (s *SimpleOrderService) RemoveProduct(orderID, productID string) error {
	order, exist := s.orders[orderID]
	if !exist {
		return errors.New("order not found")
	}

	updateProducts := []models.Product{}
	for _, p := range order.Products {
		if p.ID != productID {
			updateProducts = append(updateProducts, p)
		}
	}

	order.Products = updateProducts
	s.orders[orderID] = order
	return nil
}

func (s *SimpleOrderService) CalculateTotal(orderID string) (float64, error) {
	order, exist := s.orders[orderID]
	if !exist {
		return 0.0, errors.New("order does not exist")
	}

	var total float64
	for _, p := range order.Products {
		total += p.Price
	}

	order.Total = total
	s.orders[orderID] = order
	return total, nil
}

func (s *SimpleOrderService) CompleteOrder(orderID string) error {
	order, exist := s.orders[orderID]
	if !exist {
		return errors.New("order does not exist")
	}

	order.Status = models.Paid
	s.orders[orderID] = order
	return nil
}
