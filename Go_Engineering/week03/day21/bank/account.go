package bank

import "banking-system/transaction"

type BankAccount struct {
	AccountNumber string
	CustomerName  string
	Balance       int
}

type Bank struct {
	Accounts     map[string]BankAccount
	Transactions []transaction.Transaction
}

func NewBank() *Bank {
	return &Bank{
		Accounts:     make(map[string]BankAccount),
		Transactions: []transaction.Transaction{},
	}
}
