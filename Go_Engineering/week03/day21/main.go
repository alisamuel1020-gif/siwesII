package main

import (
	"fmt"

	"banking-system/bank"
)

func main() {
	myBank := bank.NewBank()

	err := myBank.CreateAccount("ACC001", "Samuel", 50000)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	err = myBank.CreateAccount("ACC001", "John", 100000)

	if err != nil {
		fmt.Println("Error:", err)
	}

	err = myBank.Deposit("ACC001", 20000)

	if err != nil {
		fmt.Println("Deposit error:", err)
	} else {
		fmt.Println("Deposit successful!")
	}

	err = myBank.Withdraw("ACC001", 20000)

	if err != nil {
		fmt.Println("Withdrawal error:", err)
	} else {
		fmt.Println("Withdrawal successful!")
	}

	balance, err := myBank.GetBalance("ACC001")

	if err != nil {
		fmt.Println("Balance error:", err)
	} else {
		fmt.Println("Current Account Balance:", balance)
	}

	fmt.Println("Account created successfully!")

	account := myBank.Accounts["ACC001"]

	fmt.Println("Balance after withdrawal:", account.Balance)

	fmt.Println("Account Number:", account.AccountNumber)
	fmt.Println("Customer Name:", account.CustomerName)
	fmt.Println("Balance:", account.Balance)

	err = myBank.Withdraw("ACC001", 80000)

	if err != nil {
		fmt.Println("Withdrawal error:", err)
	}

	balance, err = myBank.GetBalance("ACC999")

	if err != nil {
		fmt.Println("Balance error:", err)
	}

	err = myBank.DisplayTransactions("ACC001")

	if err != nil {
		fmt.Println("Transaction error:", err)
	}

	err = myBank.DisplayTransactions("ACC999")

	if err != nil {
		fmt.Println("Transaction error:", err)
	}
}
