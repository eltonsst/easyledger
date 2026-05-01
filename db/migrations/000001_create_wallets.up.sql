CREATE TABLE wallets (
    id TEXT PRIMARY KEY,
    customer_id TEXT NOT NULL,
    ledger_id TEXT NOT NULL,
    currency TEXT NOT NULL,
    ledger_account_id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	
	UNIQUE (customer_id, ledger_id, currency),
    UNIQUE (ledger_account_id)
);
