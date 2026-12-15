package bank

import (
	"fmt"
)

type Account struct {
	AccountNum   string
	Balance      float64
	Transactions []Transaction
	HolderName   string
}
type Transaction struct {
	Amount       float64
	Type         string
	BalanceAfter float64
}

func newAccount(AccountNum string, HolderName string) *Account {
	return &Account{AccountNum: AccountNum, Balance: 0.0, Transactions: []Transaction{}, HolderName: HolderName}
}

func (a *Account) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("Deposit amount must be positive.")

	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Deposit", Amount: amount, BalanceAfter: a.Balance})
	return nil
}

func (a *Account) withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("Withdrawal amount must be positive.")
	}
	if amount > a.Balance {
		return fmt.Errorf("Insufficient funds.")
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Withdrawal", Amount: amount, BalanceAfter: a.Balance})
	return nil
}

func (a *Account) Transfer(amount float64, toAccount *Account) error {
	if amount <= 0 {
		return fmt.Errorf("Transfer amount must be positive.")
	}
	if amount > a.Balance {
		return fmt.Errorf("Insufficient funds.")
	}
	a.Balance -= amount
	toAccount.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Transfer to " + toAccount.AccountNum, Amount: amount, BalanceAfter: a.Balance})
	toAccount.Transactions = append(toAccount.Transactions, Transaction{Type: "Transfer from " + a.AccountNum, Amount: amount, BalanceAfter: toAccount.Balance})
	return nil
}

func (a *Account) History() []Transaction {
	return a.Transactions
}
func (a *Account) GetBalance() float64 {
	return a.Balance
}
