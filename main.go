package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	bank "github.com/erekenoob/Assignment1/Bank"
	company "github.com/erekenoob/Assignment1/Company"
	library "github.com/erekenoob/Assignment1/Library"
	shapes "github.com/erekenoob/Assignment1/Shapes"
)

var scanner = bufio.NewScanner(os.Stdin)
var lib = library.Library{Books: make(map[string]library.Book)}
var comp = company.Company{Employees: make(map[uint64]company.Employee)}
var account = bank.BankAccount{}
var shapeList []shapes.Shape

func read(text string) string {
	fmt.Print(text)
	if !scanner.Scan() {
		os.Exit(0)
	}
	return strings.TrimSpace(scanner.Text())
}

func readFloat(text string) float64 {
	number, _ := strconv.ParseFloat(read(text), 64)
	return number
}

func readID() (uint64, bool) {
	id, err := strconv.ParseUint(read("ID: "), 10, 64)
	if err != nil {
		fmt.Println("ID must be a positive whole number")
		return 0, false
	}
	return id, true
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

func shapesMenu() {
	for {
		fmt.Println("\n1. Rectangle  2. Circle  3. Square  4. Triangle  5. Show all  0. Back")

		switch read("Choose: ") {
		case "1":
			width := readFloat("Width: ")
			height := readFloat("Height: ")
			if width <= 0 || height <= 0 {
				fmt.Println("Values must be positive")
				continue
			}
			shapeList = append(shapeList, shapes.Rectangle{Width: width, Height: height})
		case "2":
			radius := readFloat("Radius: ")
			if radius <= 0 {
				fmt.Println("Value must be positive")
				continue
			}
			shapeList = append(shapeList, shapes.Circle{Radius: radius})
		case "3":
			side := readFloat("Side: ")
			if side <= 0 {
				fmt.Println("Value must be positive")
				continue
			}
			shapeList = append(shapeList, shapes.Square{Side: side})
		case "4":
			a := readFloat("Side A: ")
			b := readFloat("Side B: ")
			c := readFloat("Side C: ")
			triangle := shapes.Triangle{A: a, B: b, C: c}
			if a <= 0 || b <= 0 || c <= 0 || !triangle.IsValid() {
				fmt.Println("These sides cannot form a triangle")
				continue
			}
			shapeList = append(shapeList, triangle)
		case "5":
			if len(shapeList) == 0 {
				fmt.Println("No shapes yet")
			}
			for _, s := range shapeList {
				fmt.Printf("%T: area %.2f, perimeter %.2f\n", s, s.Area(), s.Perimeter())
			}
		case "0":
			return
		default:
			fmt.Println("Wrong choice")
		}
	}
}

func companyMenu() {
	for {
		fmt.Println("\n1. Add full-time  2. Add part-time  3. List  0. Back")

		switch read("Choose: ") {
		case "1":
			id, ok := readID()
			if !ok {
				continue
			}
			name := read("Name: ")
			salary := readFloat("Salary: ")
			comp.AddEmployee(id, company.FullTimeEmployee{Name: name, Salary: salary})
		case "2":
			id, ok := readID()
			if !ok {
				continue
			}
			name := read("Name: ")
			rate := readFloat("Hourly rate: ")
			hours := readFloat("Hours: ")
			comp.AddEmployee(id, company.PartTimeEmployee{Name: name, HourlyRate: rate, Hours: hours})
		case "3":
			comp.ListEmployees()
		case "0":
			return
		default:
			fmt.Println("Wrong choice")
		}
	}
}

func bankMenu() {
	for {
		fmt.Println("\n1. Deposit  2. Withdraw  3. Balance  4. Transactions  0. Back")

		switch read("Choose: ") {
		case "1":
			account.Deposit(readFloat("Quantity: "))
		case "2":
			account.Withdraw(readFloat("Quantity: "))
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			count, _ := strconv.Atoi(read("How many transactions: "))
			var list []float64
			for i := 1; i <= count; i++ {
				list = append(list, readFloat("Transaction "+strconv.Itoa(i)+" (+ deposit, - withdraw): "))
			}
			account.ProcessTransactions(list)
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
			shapesMenu()
		case "3":
			companyMenu()
		case "4":
			bankMenu()
		case "0":
			return
		default:
			fmt.Println("Wrong choice")
		}
	}
}
