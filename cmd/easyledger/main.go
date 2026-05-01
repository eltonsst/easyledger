package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/eltonsst/easyledger/internal/httpapi"
	"github.com/eltonsst/easyledger/internal/kafkaconsumer"
	"github.com/eltonsst/easyledger/internal/platform/config"
	"github.com/eltonsst/easyledger/internal/platform/logging"
	"github.com/eltonsst/easyledger/internal/postgresstore"
	"github.com/eltonsst/easyledger/internal/tigerbeetleledger"
	"github.com/eltonsst/easyledger/internal/wallet"
)

func main() {
	cfg := config.Load()

	logger := logging.New()
	logger.Info("starting ledger service", "addr", cfg.HTTP.Addr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgresstore.NewPool(ctx, cfg.Postgres.URL)
	if err != nil {
		logger.Error("failed to connect to postgres", "err", err)
		log.Fatal(err)
	}
	defer pool.Close()
	if err := postgresstore.ApplyMigrations(ctx, pool, "db/migrations"); err != nil {
		logger.Error("failed to apply migrations", "err", err)
		log.Fatal(err)
	}
	walletStore := postgresstore.NewWalletStore(pool)

	ledger, err := tigerbeetleledger.New(cfg.TigerBeetle.ClusterID, cfg.TigerBeetle.Addresses)
	if err != nil {
		logger.Error("failed to connect to tigerbeetle", "err", err)
		log.Fatal(err)
	}
	defer ledger.Close()

	walletService := wallet.NewService(walletStore, ledger)
	walletHandler := httpapi.NewWalletHandler(logger.With("component", "http.wallets"), walletService)

	handler := httpapi.NewRouter(logger, walletHandler)

	server := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	depositsConsumer := kafkaconsumer.NewDepositConsumer(logger.With("component", "kafka.deposit"), cfg.Kafka.Brokers, cfg.Kafka.DepositTopic, cfg.Kafka.GroupID, kafkaconsumer.SimpleDepositHandler{Logger: logger.With("component", "kafka.handler")})
	defer depositsConsumer.Close()

	consumerErr := make(chan error, 1)
	serverErr := make(chan error, 1)

	go func() {
		logger.Info("deposit consumer started", "topic", cfg.Kafka.DepositTopic)
		consumerErr <- depositsConsumer.Run(ctx)
	}()

	go func() {
		logger.Info("http server listening", "addr", cfg.HTTP.Addr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server failed", "err", err)
			log.Fatal(err)
		}
	case err := <-consumerErr:
		if err != nil {
			logger.Error("deposit consumer failed", "err", err)
			log.Fatal(err)
		}
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
		log.Fatal(err)
	}

	logger.Info("server stopped")
}
