package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/eltonsst/easyledger/internal/wallet"
	"github.com/go-chi/chi"
)

type WalletHandler struct {
	logger  *slog.Logger
	wallets *wallet.Service
}

type createWalletRequest struct {
	CustomerID string `json:"customer_id"`
	LedgerID   string `json:"ledger_id"`
	Currency   string `json:"currency"`
}

func NewWalletHandler(logger *slog.Logger, wallets *wallet.Service) *WalletHandler {
	return &WalletHandler{
		logger:  logger,
		wallets: wallets,
	}
}

func (h *WalletHandler) getWalletByID(w http.ResponseWriter, r *http.Request) {
	walletID := chi.URLParam(r, "id")

	result, err := h.wallets.GetWalletByID(r.Context(), walletID)
	if err != nil {
		if errors.Is(err, wallet.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "wallet not found",
			})
			return
		}

		h.logger.Error("get wallet failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *WalletHandler) createWallet(w http.ResponseWriter, r *http.Request) {
	var req createWalletRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid json body",
		})
		return
	}

	result, err := h.wallets.CreateWallet(r.Context(), wallet.CreateWalletInput{
		CustomerID: req.CustomerID,
		LedgerID:   req.LedgerID,
		Currency:   req.Currency,
	})
	if err != nil {
		if errors.Is(err, wallet.ErrInvalidInput) {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
			return
		}

		h.logger.Error("create wallet failed", "err", err)

		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
		return
	}

	writeJSON(w, http.StatusCreated, result)
}
