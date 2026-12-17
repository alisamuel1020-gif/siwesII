package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestCreateAccount(t *testing.T) {
	db := startPostgresContainer(t)
	bank := NewBank(db)
	ctx := newTestContext(t)

	account, err := bank.CreateAccount(ctx, "Alice", 5000)
	if err != nil {
		t.Fatalf("create account: %v", err)
	}

	if account.ID <= 0 {
		t.Fatalf("expected a positive account ID, got %d", account.ID)
	}
	if account.Owner != "Alice" {
		t.Errorf("expected owner Alice, got %q", account.Owner)
	}
	if account.Balance != 5000 {
		t.Errorf("expected balance 5000, got %d", account.Balance)
	}

	got, err := bank.GetAccount(ctx, account.ID)
	if err != nil {
		t.Fatalf("get account: %v", err)
	}
	if got != account {
		t.Errorf("retrieved account = %+v, want %+v", got, account)
	}
}

func TestCreateAccountRejectsInvalidInput(t *testing.T) {
	db := startPostgresContainer(t)
	bank := NewBank(db)
	ctx := newTestContext(t)

	tests := []struct {
		name    string
		owner   string
		balance int64
	}{
		{name: "empty owner", owner: "", balance: 100},
		{name: "negative balance", owner: "Alice", balance: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := bank.CreateAccount(ctx, tt.owner, tt.balance)
			if !errors.Is(err, ErrInvalidTransfer) {
				t.Fatalf("expected ErrInvalidTransfer, got %v", err)
			}
		})
	}

	var count int
	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM accounts`,
	).Scan(&count); err != nil {
		t.Fatalf("count accounts: %v", err)
	}
	if count != 0 {
		t.Errorf("expected no accounts to be created, got %d", count)
	}
}

func TestTransferSuccess(t *testing.T) {
	db := startPostgresContainer(t)
	bank := NewBank(db)
	ctx := newTestContext(t)

	source, err := bank.CreateAccount(ctx, "Alice", 10000)
	if err != nil {
		t.Fatalf("create source account: %v", err)
	}

	destination, err := bank.CreateAccount(ctx, "Bob", 2000)
	if err != nil {
		t.Fatalf("create destination account: %v", err)
	}

	transfer, err := bank.Transfer(ctx, source.ID, destination.ID, 3000)
	if err != nil {
		t.Fatalf("transfer funds: %v", err)
	}

	if transfer.ID <= 0 {
		t.Fatalf("expected a positive transfer ID, got %d", transfer.ID)
	}
	if transfer.FromAccountID != source.ID {
		t.Errorf("source account ID = %d, want %d", transfer.FromAccountID, source.ID)
	}
	if transfer.ToAccountID != destination.ID {
		t.Errorf("destination account ID = %d, want %d", transfer.ToAccountID, destination.ID)
	}
	if transfer.Amount != 3000 {
		t.Errorf("transfer amount = %d, want 3000", transfer.Amount)
	}

	updatedSource, err := bank.GetAccount(ctx, source.ID)
	if err != nil {
		t.Fatalf("get source account: %v", err)
	}
	if updatedSource.Balance != 7000 {
		t.Errorf("source balance = %d, want 7000", updatedSource.Balance)
	}

	updatedDestination, err := bank.GetAccount(ctx, destination.ID)
	if err != nil {
		t.Fatalf("get destination account: %v", err)
	}
	if updatedDestination.Balance != 5000 {
		t.Errorf("destination balance = %d, want 5000", updatedDestination.Balance)
	}

	var transferCount, auditCount int
	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM transfers`,
	).Scan(&transferCount); err != nil {
		t.Fatalf("count transfers: %v", err)
	}
	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM transaction_audit`,
	).Scan(&auditCount); err != nil {
		t.Fatalf("count audit records: %v", err)
	}

	if transferCount != 1 {
		t.Errorf("transfer count = %d, want 1", transferCount)
	}
	if auditCount != 2 {
		t.Errorf("audit record count = %d, want 2", auditCount)
	}

	var totalAuditChange int64
	if err := db.QueryRowContext(
		ctx,
		`SELECT COALESCE(SUM(change_amount), 0) FROM transaction_audit`,
	).Scan(&totalAuditChange); err != nil {
		t.Fatalf("sum audit changes: %v", err)
	}
	if totalAuditChange != 0 {
		t.Errorf("total audit change = %d, want 0", totalAuditChange)
	}
}

func TestTransferRejectsInvalidInput(t *testing.T) {
	db := startPostgresContainer(t)
	bank := NewBank(db)
	ctx := newTestContext(t)

	first, err := bank.CreateAccount(ctx, "Alice", 1000)
	if err != nil {
		t.Fatalf("create first account: %v", err)
	}

	second, err := bank.CreateAccount(ctx, "Bob", 1000)
	if err != nil {
		t.Fatalf("create second account: %v", err)
	}

	tests := []struct {
		name   string
		fromID int64
		toID   int64
		amount int64
	}{
		{name: "zero source ID", fromID: 0, toID: second.ID, amount: 100},
		{name: "zero destination ID", fromID: first.ID, toID: 0, amount: 100},
		{name: "same account", fromID: first.ID, toID: first.ID, amount: 100},
		{name: "zero amount", fromID: first.ID, toID: second.ID, amount: 0},
		{name: "negative amount", fromID: first.ID, toID: second.ID, amount: -100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := bank.Transfer(ctx, tt.fromID, tt.toID, tt.amount)
			if !errors.Is(err, ErrInvalidTransfer) {
				t.Fatalf("expected ErrInvalidTransfer, got %v", err)
			}
		})
	}

	gotFirst, err := bank.GetAccount(ctx, first.ID)
	if err != nil {
		t.Fatalf("get first account: %v", err)
	}
	gotSecond, err := bank.GetAccount(ctx, second.ID)
	if err != nil {
		t.Fatalf("get second account: %v", err)
	}

	if gotFirst.Balance != 1000 || gotSecond.Balance != 1000 {
		t.Errorf(
			"invalid transfers changed balances: first=%d second=%d",
			gotFirst.Balance,
			gotSecond.Balance,
		)
	}
}

func TestTransferInsufficientFunds(t *testing.T) {
	db := startPostgresContainer(t)
	bank := NewBank(db)
	ctx := newTestContext(t)

	source, err := bank.CreateAccount(ctx, "Alice", 500)
	if err != nil {
		t.Fatalf("create source account: %v", err)
	}

	destination, err := bank.CreateAccount(ctx, "Bob", 1000)
	if err != nil {
		t.Fatalf("create destination account: %v", err)
	}

	_, err = bank.Transfer(ctx, source.ID, destination.ID, 600)
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}

	gotSource, err := bank.GetAccount(ctx, source.ID)
	if err != nil {
		t.Fatalf("get source account: %v", err)
	}
	gotDestination, err := bank.GetAccount(ctx, destination.ID)
	if err != nil {
		t.Fatalf("get destination account: %v", err)
	}

	if gotSource.Balance != 500 {
		t.Errorf("source balance = %d, want 500", gotSource.Balance)
	}
	if gotDestination.Balance != 1000 {
		t.Errorf("destination balance = %d, want 1000", gotDestination.Balance)
	}

	var transferCount, auditCount int
	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM transfers`,
	).Scan(&transferCount); err != nil {
		t.Fatalf("count transfers: %v", err)
	}
	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM transaction_audit`,
	).Scan(&auditCount); err != nil {
		t.Fatalf("count audit records: %v", err)
	}

	if transferCount != 0 || auditCount != 0 {
		t.Errorf(
			"failed transfer created records: transfers=%d audit=%d",
			transferCount,
			auditCount,
		)
	}
}

func TestTransferMissingAccount(t *testing.T) {
	db := startPostgresContainer(t)
	bank := NewBank(db)
	ctx := newTestContext(t)

	source, err := bank.CreateAccount(ctx, "Alice", 1000)
	if err != nil {
		t.Fatalf("create source account: %v", err)
	}

	_, err = bank.Transfer(ctx, source.ID, 999999, 100)
	if !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound, got %v", err)
	}

	gotSource, err := bank.GetAccount(ctx, source.ID)
	if err != nil {
		t.Fatalf("get source account: %v", err)
	}
	if gotSource.Balance != 1000 {
		t.Errorf("source balance = %d, want 1000", gotSource.Balance)
	}
}

func TestGetAccountNotFound(t *testing.T) {
	db := startPostgresContainer(t)
	bank := NewBank(db)
	ctx := newTestContext(t)

	_, err := bank.GetAccount(ctx, 999999)
	if !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound, got %v", err)
	}
}

func TestTransferRollsBackWhenAuditInsertionFails(t *testing.T) {
	db := startPostgresContainer(t)
	bank := NewBank(db)
	ctx := newTestContext(t)

	source, err := bank.CreateAccount(ctx, "Alice", 5000)
	if err != nil {
		t.Fatalf("create source account: %v", err)
	}

	destination, err := bank.CreateAccount(ctx, "Bob", 1000)
	if err != nil {
		t.Fatalf("create destination account: %v", err)
	}

	_, err = db.ExecContext(ctx, `
		CREATE FUNCTION reject_audit_insert()
		RETURNS TRIGGER AS $$
		BEGIN
			RAISE EXCEPTION 'simulated audit insertion failure';
		END;
		$$ LANGUAGE plpgsql;

		CREATE TRIGGER reject_audit_insert_trigger
		BEFORE INSERT ON transaction_audit
		FOR EACH ROW
		EXECUTE FUNCTION reject_audit_insert();
	`)
	if err != nil {
		t.Fatalf("create audit failure trigger: %v", err)
	}

	_, err = bank.Transfer(ctx, source.ID, destination.ID, 2000)
	if err == nil {
		t.Fatal("expected transfer to fail when audit insertion is rejected")
	}

	gotSource, err := bank.GetAccount(ctx, source.ID)
	if err != nil {
		t.Fatalf("get source account: %v", err)
	}

	gotDestination, err := bank.GetAccount(ctx, destination.ID)
	if err != nil {
		t.Fatalf("get destination account: %v", err)
	}

	if gotSource.Balance != 5000 {
		t.Errorf("source balance = %d, want 5000", gotSource.Balance)
	}

	if gotDestination.Balance != 1000 {
		t.Errorf("destination balance = %d, want 1000", gotDestination.Balance)
	}

	var transferCount, auditCount int

	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM transfers`,
	).Scan(&transferCount); err != nil {
		t.Fatalf("count transfers: %v", err)
	}

	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM transaction_audit`,
	).Scan(&auditCount); err != nil {
		t.Fatalf("count audit records: %v", err)
	}

	if transferCount != 0 {
		t.Errorf("transfer count = %d, want 0 after rollback", transferCount)
	}

	if auditCount != 0 {
		t.Errorf("audit record count = %d, want 0 after rollback", auditCount)
	}
}

func TestConcurrentTransfersPreserveBalances(t *testing.T) {
	db := startPostgresContainer(t)
	bank := NewBank(db)
	ctx := newTestContext(t)

	const (
		initialBalance = int64(100000)
		transferAmount = int64(100)
		concurrentRuns = 20
	)

	source, err := bank.CreateAccount(ctx, "Alice", initialBalance)
	if err != nil {
		t.Fatalf("create source account: %v", err)
	}

	destination, err := bank.CreateAccount(ctx, "Bob", 0)
	if err != nil {
		t.Fatalf("create destination account: %v", err)
	}

	var wg sync.WaitGroup
	errorsCh := make(chan error, concurrentRuns)

	for i := 0; i < concurrentRuns; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			transferCtx, cancel := context.WithTimeout(
				context.Background(),
				30*time.Second,
			)
			defer cancel()

			_, err := bank.Transfer(
				transferCtx,
				source.ID,
				destination.ID,
				transferAmount,
			)
			if err != nil {
				errorsCh <- err
			}
		}()
	}

	wg.Wait()
	close(errorsCh)

	for err := range errorsCh {
		t.Errorf("concurrent transfer failed: %v", err)
	}

	gotSource, err := bank.GetAccount(ctx, source.ID)
	if err != nil {
		t.Fatalf("get source account: %v", err)
	}

	gotDestination, err := bank.GetAccount(ctx, destination.ID)
	if err != nil {
		t.Fatalf("get destination account: %v", err)
	}

	expectedSource := initialBalance - concurrentRuns*transferAmount
	expectedDestination := concurrentRuns * transferAmount

	if gotSource.Balance != expectedSource {
		t.Errorf(
			"source balance = %d, want %d",
			gotSource.Balance,
			expectedSource,
		)
	}

	if gotDestination.Balance != expectedDestination {
		t.Errorf(
			"destination balance = %d, want %d",
			gotDestination.Balance,
			expectedDestination,
		)
	}

	if gotSource.Balance+gotDestination.Balance != initialBalance {
		t.Errorf(
			"total balance = %d, want %d",
			gotSource.Balance+gotDestination.Balance,
			initialBalance,
		)
	}

	var transferCount, auditCount int

	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM transfers`,
	).Scan(&transferCount); err != nil {
		t.Fatalf("count transfers: %v", err)
	}

	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM transaction_audit`,
	).Scan(&auditCount); err != nil {
		t.Fatalf("count audit records: %v", err)
	}

	if transferCount != concurrentRuns {
		t.Errorf("transfer count = %d, want %d", transferCount, concurrentRuns)
	}

	if auditCount != concurrentRuns*2 {
		t.Errorf("audit count = %d, want %d", auditCount, concurrentRuns*2)
	}
}

func TestTransactionIsolationLevels(t *testing.T) {
	db := startPostgresContainer(t)
	bank := NewBank(db)
	ctx := newTestContext(t)

	tests := []struct {
		name               string
		isolation          sql.IsolationLevel
		expectedSecondRead int64
	}{
		{
			name:               "read committed sees newly committed data",
			isolation:          sql.LevelReadCommitted,
			expectedSecondRead: 1100,
		},
		{
			name:               "repeatable read retains original snapshot",
			isolation:          sql.LevelRepeatableRead,
			expectedSecondRead: 1000,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			account, err := bank.CreateAccount(ctx, test.name, 1000)
			if err != nil {
				t.Fatalf("create account: %v", err)
			}

			reader, err := db.BeginTx(ctx, &sql.TxOptions{
				Isolation: test.isolation,
			})
			if err != nil {
				t.Fatalf("begin reader transaction: %v", err)
			}
			defer reader.Rollback()

			var firstRead int64
			if err := reader.QueryRowContext(
				ctx,
				`SELECT balance FROM accounts WHERE id = $1`,
				account.ID,
			).Scan(&firstRead); err != nil {
				t.Fatalf("first read: %v", err)
			}

			if firstRead != 1000 {
				t.Fatalf("first read = %d, want 1000", firstRead)
			}

			writer, err := db.BeginTx(ctx, &sql.TxOptions{
				Isolation: sql.LevelReadCommitted,
			})
			if err != nil {
				t.Fatalf("begin writer transaction: %v", err)
			}

			_, err = writer.ExecContext(
				ctx,
				`UPDATE accounts SET balance = balance + 100 WHERE id = $1`,
				account.ID,
			)
			if err != nil {
				_ = writer.Rollback()
				t.Fatalf("update account in writer transaction: %v", err)
			}

			if err := writer.Commit(); err != nil {
				t.Fatalf("commit writer transaction: %v", err)
			}

			var secondRead int64
			if err := reader.QueryRowContext(
				ctx,
				`SELECT balance FROM accounts WHERE id = $1`,
				account.ID,
			).Scan(&secondRead); err != nil {
				t.Fatalf("second read: %v", err)
			}

			if secondRead != test.expectedSecondRead {
				t.Errorf(
					"second read = %d, want %d",
					secondRead,
					test.expectedSecondRead,
				)
			}

			if err := reader.Commit(); err != nil {
				t.Fatalf("commit reader transaction: %v", err)
			}
		})
	}
}

func TestConcurrentOppositeDirectionTransfersAvoidDeadlocks(t *testing.T) {
	db := startPostgresContainer(t)
	bank := NewBank(db)
	ctx := newTestContext(t)

	const (
		initialBalance = int64(10000)
		transferAmount = int64(100)
		transfersEach  = 10
	)

	alice, err := bank.CreateAccount(ctx, "Alice", initialBalance)
	if err != nil {
		t.Fatalf("create Alice account: %v", err)
	}

	bob, err := bank.CreateAccount(ctx, "Bob", initialBalance)
	if err != nil {
		t.Fatalf("create Bob account: %v", err)
	}

	var wg sync.WaitGroup
	errorsCh := make(chan error, transfersEach*2)

	for i := 0; i < transfersEach; i++ {
		wg.Add(2)

		go func() {
			defer wg.Done()

			transferCtx, cancel := context.WithTimeout(
				context.Background(),
				30*time.Second,
			)
			defer cancel()

			_, err := bank.Transfer(
				transferCtx,
				alice.ID,
				bob.ID,
				transferAmount,
			)
			if err != nil {
				errorsCh <- fmt.Errorf("Alice to Bob: %w", err)
			}
		}()

		go func() {
			defer wg.Done()

			transferCtx, cancel := context.WithTimeout(
				context.Background(),
				30*time.Second,
			)
			defer cancel()

			_, err := bank.Transfer(
				transferCtx,
				bob.ID,
				alice.ID,
				transferAmount,
			)
			if err != nil {
				errorsCh <- fmt.Errorf("Bob to Alice: %w", err)
			}
		}()
	}

	wg.Wait()
	close(errorsCh)

	for err := range errorsCh {
		t.Errorf("opposite-direction transfer failed: %v", err)
	}

	gotAlice, err := bank.GetAccount(ctx, alice.ID)
	if err != nil {
		t.Fatalf("get Alice account: %v", err)
	}

	gotBob, err := bank.GetAccount(ctx, bob.ID)
	if err != nil {
		t.Fatalf("get Bob account: %v", err)
	}

	if gotAlice.Balance != initialBalance {
		t.Errorf("Alice balance = %d, want %d", gotAlice.Balance, initialBalance)
	}

	if gotBob.Balance != initialBalance {
		t.Errorf("Bob balance = %d, want %d", gotBob.Balance, initialBalance)
	}

	if gotAlice.Balance+gotBob.Balance != initialBalance*2 {
		t.Errorf(
			"combined balance = %d, want %d",
			gotAlice.Balance+gotBob.Balance,
			initialBalance*2,
		)
	}

	var transferCount int
	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM transfers`,
	).Scan(&transferCount); err != nil {
		t.Fatalf("count transfers: %v", err)
	}

	if transferCount != transfersEach*2 {
		t.Errorf("transfer count = %d, want %d", transferCount, transfersEach*2)
	}
}

func TestSerializableIsolationPreventsWriteSkew(t *testing.T) {
	db := startPostgresContainer(t)
	ctx := newTestContext(t)

	_, err := db.ExecContext(ctx, `
		CREATE TABLE on_call_staff (
			id BIGINT PRIMARY KEY,
			on_call BOOLEAN NOT NULL
		);

		INSERT INTO on_call_staff (id, on_call)
		VALUES (1, TRUE), (2, TRUE);
	`)
	if err != nil {
		t.Fatalf("create on-call staff table: %v", err)
	}

	ready := make(chan struct{}, 2)
	release := make(chan struct{})
	results := make(chan error, 2)

	for _, staffID := range []int64{1, 2} {
		go func(id int64) {
			tx, err := db.BeginTx(ctx, &sql.TxOptions{
				Isolation: sql.LevelSerializable,
			})
			if err != nil {
				results <- fmt.Errorf("begin transaction for staff %d: %w", id, err)
				return
			}
			defer tx.Rollback()

			var onCallCount int
			err = tx.QueryRowContext(
				ctx,
				`SELECT COUNT(*) FROM on_call_staff WHERE on_call = TRUE`,
			).Scan(&onCallCount)
			if err != nil {
				results <- fmt.Errorf("read on-call count for staff %d: %w", id, err)
				return
			}

			if onCallCount != 2 {
				results <- fmt.Errorf(
					"staff %d observed %d on-call members, want 2",
					id,
					onCallCount,
				)
				return
			}

			ready <- struct{}{}
			<-release

			_, err = tx.ExecContext(
				ctx,
				`UPDATE on_call_staff SET on_call = FALSE WHERE id = $1`,
				id,
			)
			if err != nil {
				results <- fmt.Errorf("update staff %d: %w", id, err)
				return
			}

			results <- tx.Commit()
		}(staffID)
	}

	for i := 0; i < 2; i++ {
		select {
		case <-ready:
		case <-ctx.Done():
			t.Fatalf("transactions did not both establish snapshots: %v", ctx.Err())
		}
	}

	close(release)

	var committed, serializationFailures int

	for i := 0; i < 2; i++ {
		err := <-results
		if err == nil {
			committed++
			continue
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "40001" {
			serializationFailures++
			continue
		}

		t.Fatalf("unexpected transaction error: %v", err)
	}

	if committed != 1 {
		t.Errorf("committed transactions = %d, want 1", committed)
	}

	if serializationFailures != 1 {
		t.Errorf(
			"serialization failures = %d, want 1",
			serializationFailures,
		)
	}

	var remainingOnCall int
	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM on_call_staff WHERE on_call = TRUE`,
	).Scan(&remainingOnCall); err != nil {
		t.Fatalf("count remaining on-call staff: %v", err)
	}

	if remainingOnCall != 1 {
		t.Errorf("remaining on-call staff = %d, want 1", remainingOnCall)
	}
}

func TestTransferRejectsDestinationBalanceOverflow(t *testing.T) {
	db := startPostgresContainer(t)
	bank := NewBank(db)
	ctx := newTestContext(t)

	maxInt64 := int64(^uint64(0) >> 1)

	from, err := bank.CreateAccount(ctx, "Alice", 1000)
	if err != nil {
		t.Fatalf("create source account: %v", err)
	}

	to, err := bank.CreateAccount(ctx, "Bob", maxInt64-50)
	if err != nil {
		t.Fatalf("create destination account: %v", err)
	}

	_, err = bank.Transfer(ctx, from.ID, to.ID, 100)
	if err == nil {
		t.Fatal("expected destination balance overflow error")
	}

	var sourceBalance, destinationBalance int64

	if err := db.QueryRowContext(
		ctx,
		`SELECT balance FROM accounts WHERE id = $1`,
		from.ID,
	).Scan(&sourceBalance); err != nil {
		t.Fatalf("read source balance: %v", err)
	}

	if err := db.QueryRowContext(
		ctx,
		`SELECT balance FROM accounts WHERE id = $1`,
		to.ID,
	).Scan(&destinationBalance); err != nil {
		t.Fatalf("read destination balance: %v", err)
	}

	if sourceBalance != 1000 {
		t.Errorf("source balance = %d, want 1000", sourceBalance)
	}

	if destinationBalance != maxInt64-50 {
		t.Errorf(
			"destination balance = %d, want %d",
			destinationBalance,
			maxInt64-50,
		)
	}

	var transferCount, auditCount int

	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM transfers`,
	).Scan(&transferCount); err != nil {
		t.Fatalf("count transfers: %v", err)
	}

	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM transaction_audit`,
	).Scan(&auditCount); err != nil {
		t.Fatalf("count audit records: %v", err)
	}

	if transferCount != 0 {
		t.Errorf("transfer count = %d, want 0", transferCount)
	}

	if auditCount != 0 {
		t.Errorf("audit count = %d, want 0", auditCount)
	}
}
