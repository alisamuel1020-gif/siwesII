package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
)

var (
	ErrInvalidTransfer   = errors.New("invalid transfer")
	ErrAccountNotFound   = errors.New("account not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
)

type Account struct {
	ID      int64
	Owner   string
	Balance int64
}

type Transfer struct {
	ID            int64
	FromAccountID int64
	ToAccountID   int64
	Amount        int64
}

type Bank struct {
	db *sql.DB
}

func NewBank(db *sql.DB) *Bank {
	return &Bank{db: db}
}

func (b *Bank) CreateAccount(
	ctx context.Context,
	owner string,
	initialBalance int64,
) (Account, error) {
	if owner == "" || initialBalance < 0 {
		return Account{}, ErrInvalidTransfer
	}

	const query = `
		INSERT INTO accounts (owner, balance)
		VALUES ($1, $2)
		RETURNING id, owner, balance
	`

	var account Account
	err := b.db.QueryRowContext(
		ctx,
		query,
		owner,
		initialBalance,
	).Scan(
		&account.ID,
		&account.Owner,
		&account.Balance,
	)
	if err != nil {
		return Account{}, fmt.Errorf("create account: %w", err)
	}

	return account, nil
}

func (b *Bank) GetAccount(
	ctx context.Context,
	accountID int64,
) (Account, error) {
	const query = `
		SELECT id, owner, balance
		FROM accounts
		WHERE id = $1
	`

	var account Account
	err := b.db.QueryRowContext(ctx, query, accountID).Scan(
		&account.ID,
		&account.Owner,
		&account.Balance,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("get account: %w", err)
	}

	return account, nil
}

func (b *Bank) Transfer(
	ctx context.Context,
	fromAccountID int64,
	toAccountID int64,
	amount int64,
) (Transfer, error) {
	if fromAccountID <= 0 ||
		toAccountID <= 0 ||
		fromAccountID == toAccountID ||
		amount <= 0 {
		return Transfer{}, ErrInvalidTransfer
	}

	tx, err := b.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return Transfer{}, fmt.Errorf("begin transfer transaction: %w", err)
	}
	defer tx.Rollback()

	accountIDs := []int64{fromAccountID, toAccountID}
	sort.Slice(accountIDs, func(i, j int) bool {
		return accountIDs[i] < accountIDs[j]
	})

	accounts := make(map[int64]Account, 2)

	for _, accountID := range accountIDs {
		const query = `
			SELECT id, owner, balance
			FROM accounts
			WHERE id = $1
			FOR UPDATE
		`

		var account Account
		err := tx.QueryRowContext(ctx, query, accountID).Scan(
			&account.ID,
			&account.Owner,
			&account.Balance,
		)
		if errors.Is(err, sql.ErrNoRows) {
			return Transfer{}, fmt.Errorf(
				"%w: %d",
				ErrAccountNotFound,
				accountID,
			)
		}
		if err != nil {
			return Transfer{}, fmt.Errorf("lock account %d: %w", accountID, err)
		}

		accounts[accountID] = account
	}

	fromAccount := accounts[fromAccountID]
	toAccount := accounts[toAccountID]

	if fromAccount.Balance < amount {
		return Transfer{}, ErrInsufficientFunds
	}

	if toAccount.Balance > int64(^uint64(0)>>1)-amount {
		return Transfer{}, errors.New("destination balance overflow")
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE accounts
		 SET balance = balance - $1, updated_at = NOW()
		 WHERE id = $2`,
		amount,
		fromAccountID,
	)
	if err != nil {
		return Transfer{}, fmt.Errorf("debit source account: %w", err)
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE accounts
		 SET balance = balance + $1, updated_at = NOW()
		 WHERE id = $2`,
		amount,
		toAccountID,
	)
	if err != nil {
		return Transfer{}, fmt.Errorf("credit destination account: %w", err)
	}

	var transfer Transfer
	err = tx.QueryRowContext(
		ctx,
		`INSERT INTO transfers (from_account_id, to_account_id, amount)
		 VALUES ($1, $2, $3)
		 RETURNING id, from_account_id, to_account_id, amount`,
		fromAccountID,
		toAccountID,
		amount,
	).Scan(
		&transfer.ID,
		&transfer.FromAccountID,
		&transfer.ToAccountID,
		&transfer.Amount,
	)
	if err != nil {
		return Transfer{}, fmt.Errorf("record transfer: %w", err)
	}

	for _, entry := range []struct {
		accountID int64
		change    int64
	}{
		{accountID: fromAccountID, change: -amount},
		{accountID: toAccountID, change: amount},
	} {
		_, err := tx.ExecContext(
			ctx,
			`INSERT INTO transaction_audit
			 (account_id, transfer_id, change_amount)
			 VALUES ($1, $2, $3)`,
			entry.accountID,
			transfer.ID,
			entry.change,
		)
		if err != nil {
			return Transfer{}, fmt.Errorf("record transaction audit: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return Transfer{}, fmt.Errorf("commit transfer transaction: %w", err)
	}

	return transfer, nil
}
