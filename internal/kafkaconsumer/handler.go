package kafkaconsumer

import (
	"context"
	"log/slog"
)

type SimpleDepositHandler struct {
	Logger *slog.Logger
}

func (h SimpleDepositHandler) HandleDeposit(ctx context.Context, event DepositEvent) error {
	h.Logger.Info("deposit received",
		"id", event.ID,
		"wallet_id", event.WalletID,
		"amount", event.Amount,
		"currency", event.Currency,
	)
	return nil
}
