package wallet

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"strconv"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("not found")
)

type Ledger interface {
	CreateAccount(ctx context.Context, in CreateAccountInput) error
}

type CreateAccountInput struct {
	AccountID  string
	WalletID   string
	CustomerID string
	LedgerID   string
	Currency   string
}

type Store interface {
	CreateWallet(ctx context.Context, in CreateWalletRecord) (Wallet, error)
	GetWalletByID(ctx context.Context, ID string) (Wallet, error)
}

type Service struct {
	store  Store
	ledger Ledger
}

func NewService(store Store, ledger Ledger) *Service {
	return &Service{store: store, ledger: ledger}
}

func (s *Service) CreateWallet(ctx context.Context, in CreateWalletInput) (Wallet, error) {
	if in.CustomerID == "" {
		return Wallet{}, fmt.Errorf("%w: customer_id is required", ErrInvalidInput)
	}
	if in.LedgerID == "" {
		return Wallet{}, fmt.Errorf("%w: ledger_id is required", ErrInvalidInput)
	}
	if in.Currency == "" {
		return Wallet{}, fmt.Errorf("%w: currency is required", ErrInvalidInput)
	}

	walletID := walletID(in)
	ledgerAccountID := ledgerAccountID(in)

	if err := s.ledger.CreateAccount(ctx, CreateAccountInput{
		AccountID:  ledgerAccountID,
		WalletID:   walletID,
		CustomerID: in.CustomerID,
		LedgerID:   in.LedgerID,
		Currency:   in.Currency,
	}); err != nil {
		return Wallet{}, fmt.Errorf("create ledger account: %w", err)
	}

	w, err := s.store.CreateWallet(ctx, CreateWalletRecord{
		ID:              walletID,
		CustomerID:      in.CustomerID,
		LedgerID:        in.LedgerID,
		Currency:        in.Currency,
		LedgerAccountID: ledgerAccountID,
	})
	if err != nil {
		return Wallet{}, fmt.Errorf("create wallet: %w", err)
	}

	return w, nil
}

func walletID(in CreateWalletInput) string {
	return "wallet-" + in.CustomerID + "-" + in.LedgerID + "-" + in.Currency
}

func ledgerAccountID(in CreateWalletInput) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(in.CustomerID + "|" + in.LedgerID + "|" + in.Currency))
	return strconv.FormatUint(h.Sum64(), 10)
}

func (s *Service) GetWalletByID(ctx context.Context, ID string) (Wallet, error) {
	if ID == "" {
		return Wallet{}, fmt.Errorf("%w: id is required", ErrInvalidInput)
	}
	w, err := s.store.GetWalletByID(ctx, ID)
	if err != nil {
		return Wallet{}, fmt.Errorf("get wallet: %w", err)
	}
	return w, nil
}
