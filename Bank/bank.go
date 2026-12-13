package bank

import "fmt"

type BankAccount struct {
	Balance float64
}

func (a *BankAccount) Deposit(quantity float64) {
	if quantity <= 0 {
		fmt.Println("Quantity must be positive")
		return
	}
	a.Balance += quantity
	fmt.Println("Deposited:", quantity)
}

func (a *BankAccount) Withdraw(quantity float64) {
	if quantity <= 0 || quantity > a.Balance {
		fmt.Println("Invalid quantity or not enough money")
		return
	}
	a.Balance -= quantity
	fmt.Println("Withdrawn:", quantity)
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) ProcessTransactions(list []float64) {
	for _, quantity := range list {
		if quantity > 0 {
			a.Deposit(quantity)
		} else {
			a.Withdraw(-quantity)
		}
	}
}
