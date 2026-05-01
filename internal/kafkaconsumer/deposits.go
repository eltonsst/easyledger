package kafkaconsumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/segmentio/kafka-go"
)

type DepositEvent struct {
	ID       string `json:"id"`
	WalletID string `json:"wallet_id"`
	Amount   uint64 `json:"amount"`
	Currency string `json:"currency"`
}

type DepositHandler interface {
	HandleDeposit(ctx context.Context, event DepositEvent) error
}

type DepositConsumer struct {
	logger  *slog.Logger
	reader  *kafka.Reader
	handler DepositHandler
}

func NewDepositConsumer(logger *slog.Logger, brokers []string, topic, groupID string, handler DepositHandler) *DepositConsumer {
	return &DepositConsumer{
		logger: logger,
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: brokers,
			Topic:   topic,
			GroupID: groupID,
		}),
		handler: handler,
	}
}

func (c *DepositConsumer) Close() error {
	return c.reader.Close()
}

func (c *DepositConsumer) Run(ctx context.Context) error {
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			return fmt.Errorf("fetch deposit message: %w", err)
		}

		var event DepositEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			c.logger.Error("invalid deposit message", "err", err)

			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				return fmt.Errorf("commit invalid deposit message: %w", err)
			}
			continue
		}

		if err := c.handler.HandleDeposit(ctx, event); err != nil {
			return fmt.Errorf("handle deposit message: %w", err)
		}

		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			return fmt.Errorf("commit deposit message: %w", err)
		}
	}
}
