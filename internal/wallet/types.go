package wallet

type CreateWalletInput struct {
	CustomerID string
	LedgerID   string
	Currency   string
}

type CreateWalletRecord struct {
	ID              string
	CustomerID      string
	LedgerID        string
	Currency        string
	LedgerAccountID string
}

type Wallet struct {
	ID              string `json:"id"`
	CustomerID      string `json:"customer_id"`
	LedgerID        string `json:"ledger_id"`
	Currency        string `json:"currency"`
	LedgerAccountID string `json:"ledger_account_id"`
}
