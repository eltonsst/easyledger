package tigerbeetleledger

import (
	"context"
	"fmt"
	"strconv"

	"github.com/eltonsst/easyledger/internal/wallet"
	tb "github.com/tigerbeetle/tigerbeetle-go"
)

const (
	ledgerPartition uint32 = 1
	accountCode     uint16 = 123
)

type Ledger struct {
	client tb.Client
}

func New(clusterID uint64, addresses []string) (*Ledger, error) {
	client, err := tb.NewClient(tb.ToUint128(clusterID), addresses)
	if err != nil {
		return nil, fmt.Errorf("create tigerbeetle client: %w", err)
	}
	return &Ledger{client: client}, nil
}

func (l *Ledger) Close() {
	l.client.Close()
}

func (l *Ledger) CreateAccount(ctx context.Context, in wallet.CreateAccountInput) error {
	id, err := strconv.ParseUint(in.AccountID, 10, 64)
	if err != nil {
		return fmt.Errorf("parse account id: %w", err)
	}
	results, err := l.client.CreateAccounts([]tb.Account{
		{
			ID:     tb.ToUint128(id),
			Ledger: ledgerPartition,
			Code:   accountCode,
			Flags:  0,
		},
	})
	if err != nil {
		return fmt.Errorf("create account: %w", err)
	}

	for _, result := range results {
		switch result.Status {
		case tb.AccountCreated, tb.AccountExists:
			return nil
		default:
			return fmt.Errorf("create account failed: %s", result.Status)
		}
	}

	return nil
}
