package models

import (
	"fmt"
	"strings"
)

type Library struct {
	Books []Book
}

func (l *Library) AddBook(b Book) {
	l.Books = append(l.Books, b)
}

func (l *Library) PrintContent() {
	for _, book := range l.Books {
		fmt.Println(book.Description())
	}
}

func (l *Library) FindBook(title string) *Book {
	for i := range l.Books {
		if strings.Contains(strings.ToLower(l.Books[i].Title), strings.ToLower(title)) {
			return &l.Books[i]
		}
	}
	return nil
}
