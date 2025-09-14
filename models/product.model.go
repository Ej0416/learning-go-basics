package models

import "fmt"

type Product struct {
	ID    string
	Name  string
	Price float64
	Stock int
}

func (p Product) Description() string {
	description := fmt.Sprintf(`Product Description: 
	ID: %s
	Name: %s
	Price: %.2f
	Stock: %d`, p.ID, p.Name, p.Price, p.Stock)
	return description
}
