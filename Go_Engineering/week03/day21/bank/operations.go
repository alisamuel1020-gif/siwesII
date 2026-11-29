package bank

import (
	"fmt"

	"banking-system/transaction"
)

func (b *Bank) CreateAccount(
	accountNumber string,
	customerName string,
	initialDeposit int,
) error {

	if accountNumber == "" {
		return fmt.Errorf("account number cannot be empty")
	}

	if customerName == "" {
		return fmt.Errorf("customer name cannot be empty")
	}

	if initialDeposit < 0 {
		return fmt.Errorf("initial deposit cannot be negative")
	}

	if _, exists := b.Accounts[accountNumber]; exists {
		return fmt.Errorf("account number already exists")
	}

	account := BankAccount{
		AccountNumber: accountNumber,
		CustomerName:  customerName,
		Balance:       initialDeposit,
	}

	b.Accounts[accountNumber] = account

	return nil
}

func (b *Bank) Deposit(accountNumber string, amount int) error {
	account, exists := b.Accounts[accountNumber]

	if !exists {
		return fmt.Errorf("account not found")
	}

	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than zero")
	}

	account.Balance += amount
	b.Accounts[accountNumber] = account

	b.Transactions = append(b.Transactions, transaction.Transaction{
		AccountNumber: accountNumber,
		Type:          "DEPOSIT",
		Amount:        amount,
		BalanceAfter:  account.Balance,
	})

	return nil
}

func (b *Bank) Withdraw(accountNumber string, amount int) error {
	account, exists := b.Accounts[accountNumber]

	if !exists {
		return fmt.Errorf("account not found")
	}

	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than zero")
	}

	if account.Balance < amount {
		return fmt.Errorf("insufficient funds")
	}

	account.Balance -= amount
	b.Accounts[accountNumber] = account

	b.Transactions = append(b.Transactions, transaction.Transaction{
		AccountNumber: accountNumber,
		Type:          "WITHDRAWAL",
		Amount:        amount,
		BalanceAfter:  account.Balance,
	})

	return nil
}

func (b *Bank) GetBalance(accountNumber string) (int, error) {
	account, exists := b.Accounts[accountNumber]

	if !exists {
		return 0, fmt.Errorf("account not found")
	}

	return account.Balance, nil
}

func (b *Bank) DisplayTransactions(accountNumber string) error {
	_, exists := b.Accounts[accountNumber]

	if !exists {
		return fmt.Errorf("account not found")
	}

	fmt.Println("====== TRANSACTION HISTORY ======")

	for _, record := range b.Transactions {
		if record.AccountNumber == accountNumber {
			fmt.Println("Type:", record.Type)
			fmt.Println("Amount:", record.Amount)
			fmt.Println("Balance After:", record.BalanceAfter)
			fmt.Println("-------------------------")
		}
	}

	return nil
}
