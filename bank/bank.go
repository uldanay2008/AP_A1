package bank

import "fmt"

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func NewBankAccount(accountNumber string, holderName string) *BankAccount {
	return &BankAccount{
		AccountNumber: accountNumber,
		HolderName:    holderName,
		Balance:       0,
		Transactions:  []string{},
	}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than zero")
	}

	a.Balance += amount
	a.Transactions = append(
		a.Transactions,
		fmt.Sprintf("Deposit: +%.2f", amount),
	)

	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdraw amount must be greater than zero")
	}

	if amount > a.Balance {
		return fmt.Errorf("insufficient funds")
	}

	a.Balance -= amount
	a.Transactions = append(
		a.Transactions,
		fmt.Sprintf("Withdraw: -%.2f", amount),
	)

	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) GetTransactionHistory() []string {
	return a.Transactions
}

func RunBank() {
	account := NewBankAccount("ACC001", "Uldanay")

	for {
		fmt.Println("\n=== Bank Menu ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Show Balance")
		fmt.Println("4. Transaction History")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var amount float64
			fmt.Print("Enter amount: ")
			fmt.Scan(&amount)

			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful!")
			}

		case 2:
			var amount float64
			fmt.Print("Enter amount: ")
			fmt.Scan(&amount)

			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful!")
			}

		case 3:
			fmt.Printf("Balance: %.2f\n", account.GetBalance())

		case 4:
			history := account.GetTransactionHistory()
			if len(history) == 0 {
				fmt.Println("No transactions.")
			} else {
				for _, transaction := range history {
					fmt.Println(transaction)
				}
			}

		case 0:
			return

		default:
			fmt.Println("Invalid option.")
		}
	}
}
