package models

import "fmt"

type OrderStatus int

const (
	Pending OrderStatus = iota
	Paid
	Shipped
	Canceled
)

type Order struct {
	Customer Customer
	Products []Product
	ID       string
	Total    float64
	Status   OrderStatus
}

func (o Order) Details() string {
	details := fmt.Sprintf(`Order Details
	Customer ID: %s
	Customer Name: %s
	Customer Email: %s
	Order ID: %s
	Total: %.2f
	Status %s
	`, o.Customer.ID, o.Customer.Name, o.Customer.Email, o.ID, o.Total, o.GetStatusString())

	for _, p := range o.Products {
		details += fmt.Sprintf(`Products:
		- ID: %s
		- Name: %s
		- Price: %.2f
		`, p.ID, p.Name, p.Price)
	}

	return details
}

func (o Order) GetStatusString() string {
	switch o.Status {
	case Pending:
		return "Pending"
	case Paid:
		return "Paid"
	case Shipped:
		return "Shipped"
	case Canceled:
		return "Canceled"
	default:
		return ""
	}
}
