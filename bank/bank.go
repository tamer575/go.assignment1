package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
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
		fmt.Println("Invalid number.")
		return 0, false
	}
	return amt, true
}

func Run() {
	sc := bufio.NewScanner(os.Stdin)
	accounts := make(map[string]*Account)
	for {
		fmt.Println("\n=== Bank Account ===")
		fmt.Println("1.Create Account  2. Log in  0. Exit")
		if !sc.Scan() {
			return
		}
		switch strings.TrimSpace(sc.Text()) {
		case "1":
			num := readLine(sc, "Enter Account Number: ")
			if num == "" {
				fmt.Println("Account number cannot be empty.")
				continue
			}
			if _, ok := accounts[num]; ok {
				fmt.Println("Account already exists.")
				continue
			}
			name := readLine(sc, "Enter Holder Name: ")
			accounts[num] = newAccount(num, name)
			fmt.Println("Account created.")
		case "2":
			num := readLine(sc, "Enter Account Number: ")
			acc, ok := accounts[num]
			if !ok {
				fmt.Println("Account not found.")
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

func Menu(sc *bufio.Scanner, account *Account, accounts map[string]*Account) {
	for {
		fmt.Println("\n=== Bank Account ===")
		fmt.Println("1.Get Balance  2. Deposit  3. Transfer  4. History  5. Withdraw  0. Exit")
		fmt.Print("> ")
		if !sc.Scan() {
			return
		}
		switch strings.TrimSpace(sc.Text()) {
		case "1":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "2":
			if amt, ok := readAmount(sc); ok {
				if err := account.Deposit(amt); err != nil {
					fmt.Println(err)
				} else {
					fmt.Println("Deposit successful.")
				}
			}
		case "3":
			to, ok := accounts[readLine(sc, "Recipient Account Number: ")]
			if !ok || to == account {
				fmt.Println("Invalid recipient.")
				continue
			}
			if amt, ok := readAmount(sc); ok {
				if err := account.Transfer(amt, to); err != nil {
					fmt.Println(err)
				} else {
					fmt.Println("Transfer successful.")
				}
			}
		case "4":
			h := account.History()
			if len(h) == 0 {
				fmt.Println("No transactions.")
			}
			for i, t := range h {
				fmt.Printf("%d. %s: %.2f (balance: %.2f)\n", i+1, t.Type, t.Amount, t.BalanceAfter)
			}
		case "5":
			if amt, ok := readAmount(sc); ok {
				if err := account.withdraw(amt); err != nil {
					fmt.Println(err)
				} else {
					fmt.Println("Withdrawal successful.")
				}
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
