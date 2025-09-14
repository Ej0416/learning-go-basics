package models

import (
	"fmt"
	"strings"
)

type Book struct {
	Title  string
	Author string
}

func (b Book) Description() string {
	return fmt.Sprintf("%s by %s", b.Title, b.Author)
}

func (b *Book) Rename(newTitle string) {
	b.Title = newTitle
}

func (b Book) IsAuthor(name string) bool {
	return strings.EqualFold(b.Author, name)
}

func (b *Book) Update(newTitle, newAuthor string) {
	b.Title = newTitle
	b.Author = newAuthor
}

func (b Book) TitleLength() int {
	return len(b.Title)
}
