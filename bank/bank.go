package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}
type Transaction struct {
	Amount       float64
	Type         string
	BalanceAfter float64
}

func newAccount(number, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder, Transactions: []Transaction{}}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")

	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Deposit", Amount: amount, BalanceAfter: a.Balance})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds")
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Withdrawal", Amount: amount, BalanceAfter: a.Balance})
	return nil
}

func (a *BankAccount) Transfer(amount float64, toAccount *BankAccount) error {
	if amount <= 0 {
		return fmt.Errorf("transfer amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds")
	}
	a.Balance -= amount
	toAccount.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Transfer to " + toAccount.AccountNumber, Amount: amount, BalanceAfter: a.Balance})
	toAccount.Transactions = append(toAccount.Transactions, Transaction{Type: "Transfer from " + a.AccountNumber, Amount: amount, BalanceAfter: toAccount.Balance})
	return nil
}

func (a *BankAccount) History() []Transaction {
	return a.Transactions
}
func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func readLine(sc *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	if !sc.Scan() {
		return ""
	}
	return strings.TrimSpace(sc.Text())
}

func readAmount(sc *bufio.Scanner) (float64, bool) {
	amt, err := strconv.ParseFloat(readLine(sc, "Amount: "), 64)
	if err != nil {
		fmt.Println("Error: invalid number")
		return 0, false
	}
	return amt, true
}
func Run(sc *bufio.Scanner) {
	accounts := make(map[string]*BankAccount)
	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Create account  2. Log in  0. Back")
		fmt.Print("> ")
		if !sc.Scan() {
			return
		}
		switch strings.TrimSpace(sc.Text()) {
		case "1":
			num := readLine(sc, "Account number: ")
			if num == "" {
				fmt.Println("Error: account number cannot be empty")
				continue
			}
			if _, ok := accounts[num]; ok {
				fmt.Println("Error: account already exists")
				continue
			}
			name := readLine(sc, "Holder name: ")
			accounts[num] = newAccount(num, name)
			fmt.Println("Account created.")
		case "2":
			num := readLine(sc, "Account number: ")
			acc, ok := accounts[num]
			if !ok {
				fmt.Println("Error: account not found")
				continue
			}
			Menu(sc, acc, accounts)
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}

func Menu(sc *bufio.Scanner, account *BankAccount, accounts map[string]*BankAccount) {
	for {
		fmt.Printf("\n=== Account %s (%s) ===\n", account.AccountNumber, account.HolderName)
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  5. Transfer  0. Back")
		fmt.Print("> ")
		if !sc.Scan() {
			return
		}
		switch strings.TrimSpace(sc.Text()) {
		case "1":
			if amt, ok := readAmount(sc); ok {
				if err := account.Deposit(amt); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Println("Deposit successful.")
				}
			}
		case "2":
			if amt, ok := readAmount(sc); ok {
				if err := account.Withdraw(amt); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Println("Withdrawal successful.")
				}
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			h := account.History()
			if len(h) == 0 {
				fmt.Println("No transactions.")
			}
			for i, t := range h {
				fmt.Printf("%d. %s: %.2f (balance: %.2f)\n", i+1, t.Type, t.Amount, t.BalanceAfter)
			}
		case "5":
			to, ok := accounts[readLine(sc, "Recipient account number: ")]
			if !ok || to == account {
				fmt.Println("Error: invalid recipient")
				continue
			}
			if amt, ok := readAmount(sc); ok {
				if err := account.Transfer(amt, to); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Println("Transfer successful.")
				}
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
