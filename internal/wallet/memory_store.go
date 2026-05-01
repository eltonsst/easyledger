package wallet

import (
	"context"
	"sync"
)

type MemoryStore struct {
	mu      sync.Mutex
	wallets map[string]Wallet
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		wallets: make(map[string]Wallet),
	}
}

func (s *MemoryStore) CreateWallet(ctx context.Context, in CreateWalletRecord) (Wallet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	w := Wallet{
		ID:              in.ID,
		CustomerID:      in.CustomerID,
		LedgerID:        in.LedgerID,
		Currency:        in.Currency,
		LedgerAccountID: in.LedgerAccountID,
	}
	s.wallets[in.ID] = w
	return w, nil
}

func (s *MemoryStore) GetWalletByID(ctx context.Context, ID string) (Wallet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	w, ok := s.wallets[ID]
	if !ok {
		return Wallet{}, ErrNotFound
	}
	return w, nil
}
