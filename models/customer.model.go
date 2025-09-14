package models

import "fmt"

type Customer struct {
	ID    string
	Name  string
	Email string
}

func (c Customer) Description() string {
	description := fmt.Sprintf(`Customer Description
	ID: %s
	Name: %s
	Email: %s`, c.ID, c.Name, c.Email)
	return description
}
