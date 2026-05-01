package wallet_test

import (
	"context"
	"testing"

	"github.com/eltonsst/easyledger/internal/wallet"
	"github.com/stretchr/testify/require"
)

type FakeStore struct {
	createWalletFunc  func(ctx context.Context, in wallet.CreateWalletRecord) (wallet.Wallet, error)
	getWalletByIDFunc func(ctx context.Context, ID string) (wallet.Wallet, error)
}

type FakeLedger struct {
	createAccountFunc func(ctx context.Context, in wallet.CreateAccountInput) error
}

func (s FakeStore) CreateWallet(ctx context.Context, in wallet.CreateWalletRecord) (wallet.Wallet, error) {
	return s.createWalletFunc(ctx, in)
}

func (s FakeStore) GetWalletByID(ctx context.Context, ID string) (wallet.Wallet, error) {
	return s.getWalletByIDFunc(ctx, ID)
}

func (l FakeLedger) CreateAccount(ctx context.Context, in wallet.CreateAccountInput) error {
	return l.createAccountFunc(ctx, in)
}

func TestService_CreateWallet(t *testing.T) {
	store := FakeStore{
		createWalletFunc: func(ctx context.Context, in wallet.CreateWalletRecord) (wallet.Wallet, error) {
			return wallet.Wallet{
				ID:              in.ID,
				CustomerID:      in.CustomerID,
				LedgerID:        in.LedgerID,
				Currency:        in.Currency,
				LedgerAccountID: in.LedgerAccountID,
			}, nil
		},
		getWalletByIDFunc: func(ctx context.Context, ID string) (wallet.Wallet, error) {
			t.Fatal("GetWalletByID should not be called")
			return wallet.Wallet{}, nil
		},
	}

	var gotAccount wallet.CreateAccountInput

	ledger := FakeLedger{
		createAccountFunc: func(ctx context.Context, in wallet.CreateAccountInput) error {
			gotAccount = in
			return nil
		},
	}
	service := wallet.NewService(store, ledger)

	gotWallet, err := service.CreateWallet(context.Background(), wallet.CreateWalletInput{
		CustomerID: "cust-123",
		LedgerID:   "ledger-1",
		Currency:   "EUR",
	})

	require.NoError(t, err)

	if gotWallet.ID != "wallet-cust-123-ledger-1-EUR" {
		t.Fatalf("wallet ID mismatch: got %q", gotWallet.ID)
	}

	require.Equal(t, wallet.CreateAccountInput{
		AccountID:  "2468728214304858514",
		WalletID:   "wallet-cust-123-ledger-1-EUR",
		CustomerID: "cust-123",
		LedgerID:   "ledger-1",
		Currency:   "EUR",
	}, gotAccount)

	require.Equal(t, "2468728214304858514", gotWallet.LedgerAccountID)
}
