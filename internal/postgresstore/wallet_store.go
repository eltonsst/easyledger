package postgresstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/eltonsst/easyledger/internal/postgresstore/dbsqlc"
	"github.com/eltonsst/easyledger/internal/wallet"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WalletStore struct {
	queries *dbsqlc.Queries
}

func NewWalletStore(pool *pgxpool.Pool) *WalletStore {
	return &WalletStore{
		queries: dbsqlc.New(pool),
	}
}

func (s *WalletStore) CreateWallet(ctx context.Context, in wallet.CreateWalletRecord) (wallet.Wallet, error) {
	row, err := s.queries.CreateWallet(ctx, dbsqlc.CreateWalletParams{
		ID:              in.ID,
		CustomerID:      in.CustomerID,
		LedgerID:        in.LedgerID,
		Currency:        in.Currency,
		LedgerAccountID: in.LedgerAccountID,
	})
	if err != nil {
		return wallet.Wallet{}, fmt.Errorf("create wallet row: %w", err)
	}
	return wallet.Wallet{
		ID:              row.ID,
		CustomerID:      row.CustomerID,
		LedgerID:        row.LedgerID,
		Currency:        row.Currency,
		LedgerAccountID: row.LedgerAccountID,
	}, nil
}

func (s *WalletStore) GetWalletByID(ctx context.Context, ID string) (wallet.Wallet, error) {
	row, err := s.queries.GetWallet(ctx, ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return wallet.Wallet{}, wallet.ErrNotFound
		}
		return wallet.Wallet{}, fmt.Errorf("get wallet row: %w", err)
	}
	return wallet.Wallet{
		ID:              row.ID,
		CustomerID:      row.CustomerID,
		LedgerID:        row.LedgerID,
		Currency:        row.Currency,
		LedgerAccountID: row.LedgerAccountID,
	}, nil
}
