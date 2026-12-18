package library

import "fmt"

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	Books map[string]Book
}

func (l *Library) AddBook(book Book) {
	if _, ok := l.Books[book.ID]; ok {
		fmt.Println("This ID already exists")
		return
	}
	l.Books[book.ID] = book
	fmt.Println("Book added")
}

func (l *Library) BorrowBook(id string) {
	book, ok := l.Books[id]
	if !ok || book.IsBorrowed {
		fmt.Println("Book is not available")
		return
	}
	book.IsBorrowed = true
	l.Books[id] = book
	fmt.Println("Book borrowed")
}

func (l *Library) ReturnBook(id string) {
	book, ok := l.Books[id]
	if !ok || !book.IsBorrowed {
		fmt.Println("Cannot return this book")
		return
	}
	book.IsBorrowed = false
	l.Books[id] = book
	fmt.Println("Book returned")
}

func (l *Library) ListAvailableBooks() {
	found := false
	for _, book := range l.Books {
		if !book.IsBorrowed {
			fmt.Println(book.ID, book.Title, book.Author)
			found = true
		}
	}
	if !found {
		fmt.Println("No available books")
	}
}
