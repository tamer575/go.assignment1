package library

import (
	"bufio"
	"fmt"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	b, ok := l.books[id]
	if !ok {
		return fmt.Errorf("book %s not found", id)
	}
	if b.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	b.IsBorrowed = true
	l.books[id] = b
	return nil
}

func (l *Library) ReturnBook(id string) error {
	b, ok := l.books[id]
	if !ok {
		return fmt.Errorf("book %s not found", id)
	}
	if !b.IsBorrowed {
		return fmt.Errorf("book %s was not borrowed", id)
	}
	b.IsBorrowed = false
	l.books[id] = b
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var res []Book
	for _, b := range l.books {
		if !b.IsBorrowed {
			res = append(res, b)
		}
	}
	return res
}

func read(sc *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	sc.Scan()
	return strings.TrimSpace(sc.Text())
}

func Run(sc *bufio.Scanner) {
	lib := NewLibrary()
	for {
		fmt.Println("\n--- Library ---\n1. Add book\n2. Borrow book\n3. Return book\n4. List available\n0. Back")
		switch read(sc, "Choose: ") {
		case "1":
			b := Book{
				ID:     read(sc, "ID: "),
				Title:  read(sc, "Title: "),
				Author: read(sc, "Author: "),
			}
			if err := lib.AddBook(b); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added")
			}
		case "2":
			if err := lib.BorrowBook(read(sc, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed")
			}
		case "3":
			if err := lib.ReturnBook(read(sc, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books")
			}
			for _, b := range books {
				fmt.Printf("[%s] %s by %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
