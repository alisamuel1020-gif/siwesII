package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"
)

const concurrentWorkers = 40

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := LoadPoolConfig()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	fmt.Println("===== POSTGRESQL CONNECTION POOL =====")
	fmt.Printf("Host: %s\n", cfg.Host)
	fmt.Printf("Port: %s\n", cfg.Port)
	fmt.Printf("Database: %s\n", cfg.Database)
	fmt.Printf("Maximum open connections: %d\n", cfg.MaxOpenConns)
	fmt.Printf("Maximum idle connections: %d\n", cfg.MaxIdleConns)
	fmt.Printf("Connection maximum lifetime: %s\n", cfg.ConnMaxLifetime)
	fmt.Printf("Connection maximum idle time: %s\n", cfg.ConnMaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	db, err := OpenPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("open connection pool: %w", err)
	}
	defer db.Close()

	fmt.Println("\nDatabase connection successful.")

	printPoolStats("INITIAL POOL STATISTICS", db)

	if err := runConcurrentQueries(ctx, db, concurrentWorkers); err != nil {
		return fmt.Errorf("run concurrent queries: %w", err)
	}

	printPoolStats("POOL STATISTICS AFTER WORKLOAD", db)

	return nil
}

func runConcurrentQueries(ctx context.Context, db *sql.DB, workers int) error {
	if workers <= 0 {
		return fmt.Errorf("worker count must be greater than zero")
	}

	var wg sync.WaitGroup
	errCh := make(chan error, workers)

	start := time.Now()

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func(workerID int) {
			defer wg.Done()

			var result int

			err := db.QueryRowContext(
				ctx,
				"SELECT 1 FROM pg_sleep(0.1)",
			).Scan(&result)

			if err != nil {
				errCh <- fmt.Errorf("worker %d: %w", workerID, err)
			}
		}(i + 1)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		if err != nil {
			return err
		}
	}

	fmt.Printf(
		"\nCompleted %d concurrent queries in %s.\n",
		workers,
		time.Since(start).Round(time.Millisecond),
	)

	return nil
}

func printPoolStats(label string, db *sql.DB) {
	stats := db.Stats()

	fmt.Printf("\n===== %s =====\n", label)
	fmt.Printf("Open connections: %d\n", stats.OpenConnections)
	fmt.Printf("In-use connections: %d\n", stats.InUse)
	fmt.Printf("Idle connections: %d\n", stats.Idle)
	fmt.Printf("Wait count: %d\n", stats.WaitCount)
	fmt.Printf("Wait duration: %s\n", stats.WaitDuration)
	fmt.Printf("Maximum open connections: %d\n", stats.MaxOpenConnections)

	fmt.Println("Connection closure counters:")
	fmt.Printf("  Max idle closed: %d\n", stats.MaxIdleClosed)
	fmt.Printf("  Max idle time closed: %d\n", stats.MaxIdleTimeClosed)
	fmt.Printf("  Max lifetime closed: %d\n", stats.MaxLifetimeClosed)
}
