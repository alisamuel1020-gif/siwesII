package transaction

type Transaction struct {
	AccountNumber string
	Type          string
	Amount        int
	BalanceAfter  int
}
