package postgresstore_test

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/eltonsst/easyledger/internal/postgresstore"
	"github.com/eltonsst/easyledger/internal/wallet"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func findRepoRoot(t *testing.T) string {
	dir, err := os.Getwd()
	require.NoError(t, err)

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find repo root containing go.mod")
		}

		dir = parent
	}
}

func TestWalletStore_CreateWallet(t *testing.T) {
	ctx := context.Background()

	dbName := "ledger"
	dbUser := "postgres"
	dbPassword := "postgres"

	postgresContainer, err := postgres.Run(ctx, "postgres:16-alpine", postgres.WithDatabase(dbName), postgres.WithUsername(dbUser), postgres.WithPassword(dbPassword), postgres.BasicWaitStrategies())
	defer func() {
		if err := testcontainers.TerminateContainer(postgresContainer); err != nil {
			log.Printf("failed to terminate container: %s", err)
		}
	}()

	testcontainers.CleanupContainer(t, postgresContainer)
	require.NoError(t, err)

	dbURL, err := postgresContainer.ConnectionString(ctx)
	require.NoError(t, err)

	pool, err := postgresstore.NewPool(ctx, dbURL)
	defer pool.Close()
	require.NoError(t, err)

	repoRoot := findRepoRoot(t)
	migrationDir := filepath.Join(repoRoot, "db", "migrations")

	require.NoError(t, postgresstore.ApplyMigrations(ctx, pool, migrationDir))

	t.Run("Test inserting a wallet", func(t *testing.T) {
		store := postgresstore.NewWalletStore(pool)

		insertedWallet, err := store.CreateWallet(ctx, wallet.CreateWalletRecord{
			ID:              "wallet-cust-123-ledger-1-EUR",
			CustomerID:      "cust-123",
			LedgerID:        "ledger-1",
			Currency:        "EUR",
			LedgerAccountID: "ledger-account-cust-123-ledger-1-EUR",
		})
		require.NoError(t, err)

		gotWallet, err := store.GetWalletByID(ctx, insertedWallet.ID)
		require.NoError(t, err)

		if gotWallet.ID != insertedWallet.ID {
			t.Fatalf("id mismatch: got %q", gotWallet.ID)
		}

		if gotWallet.CustomerID != "cust-123" {
			t.Fatalf("customer_id mismatch: got %q", gotWallet.CustomerID)
		}

		if gotWallet.LedgerID != "ledger-1" {
			t.Fatalf("ledger_id mismatch: got %q", gotWallet.LedgerID)
		}

		if gotWallet.Currency != "EUR" {
			t.Fatalf("currency mismatch: got %q", gotWallet.Currency)
		}

		if gotWallet.LedgerAccountID != "ledger-account-cust-123-ledger-1-EUR" {
			t.Fatalf("ledger_account_id mismatch: got %q", gotWallet.LedgerAccountID)
		}
	})
}
