package memoryledger

import (
	"context"
	"sync"

	"github.com/eltonsst/easyledger/internal/wallet"
)

type Ledger struct {
	mu       sync.Mutex
	accounts map[string]wallet.CreateAccountInput
}

func New() *Ledger {
	return &Ledger{
		accounts: make(map[string]wallet.CreateAccountInput),
	}
}

func (l *Ledger) CreateAccount(ctx context.Context, in wallet.CreateAccountInput) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if _, ok := l.accounts[in.AccountID]; ok {
		return nil
	}

	l.accounts[in.AccountID] = in
	return nil
}
