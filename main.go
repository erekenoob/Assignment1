package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"github.com/erekenoob/Assignment1/Bank"
	"github.com/erekenoob/Assignment1/Company"
	"github.com/erekenoob/Assignment1/Library"
	"github.com/erekenoob/Assignment1/Shapes"
)

var scanner = bufio.NewScanner(os.Stdin)
var lib = library.Library{Books: make(map[string]library.Book)}
var account = bank.BankAccount{}

func read(text string) string {
	fmt.Print(text)
	scanner.Scan()
	return scanner.Text()
}

func readAmount() float64 {
	amount, _ := strconv.ParseFloat(read("Quantity: "), 64) // не число → 0
	return amount
}

func libraryMenu() {
	for {
		fmt.Println("\n1. Add  2. Borrow  3. Return  4. List  0. Back")

		switch read("Choose: ") {
		case "1":
			id := read("ID: ")
			title := read("Title: ")
			author := read("Author: ")
			lib.AddBook(library.Book{ID: id, Title: title, Author: author})
		case "2":
			lib.BorrowBook(read("ID: "))
		case "3":
			lib.ReturnBook(read("ID: "))
		case "4":
			lib.ListAvailableBooks()
		case "0":
			return
		default:
			fmt.Println("Wrong choice")
		}
	}
}

func showShapes() {
	list := []shapes.Shape{
		shapes.Rectangle{Width: 4, Height: 5},
		shapes.Circle{Radius: 3},
		shapes.Square{Side: 4},
		shapes.Triangle{A: 3, B: 4, C: 5},
	}

	for _, s := range list {
		fmt.Printf("%T: area %.2f, perimeter %.2f\n", s, s.Area(), s.Perimeter())
	}
}

func showCompany() {
	c := company.Company{Employees: make(map[uint32]company.Employee)}

	c.AddEmployee(1, company.FullTimeEmployee{Name: "Yertore", Salary: 300000})
	c.AddEmployee(2, company.PartTimeEmployee{Name: "Boks", Score: 2000, Hours: 80})

	c.ListEmployees()
}

func bankMenu() {
	for {
		fmt.Println("\n1. Deposit  2. Withdraw  3. Balance  4. Test transactions  0. Back")

		switch read("Choose: ") {
		case "1":
			account.Deposit(readAmount())
		case "2":
			account.Withdraw(readAmount())
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			account.ProcessTransactions([]float64{1000, -300, 500})
		case "0":
			return
		default:
			fmt.Println("Wrong choice")
		}
	}
}

func main() {
	for {
		fmt.Println("\n1. Library  2. Shapes  3. Company  4. Bank  0. Exit")

		switch read("Choose: ") {
		case "1":
			libraryMenu()
		case "2":
			showShapes()
		case "3":
			showCompany()
		case "4":
			bankMenu()
		case "0":
			return
		default:
			fmt.Println("Wrong choice")
		}
	}
}
