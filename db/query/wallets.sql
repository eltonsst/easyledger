
-- name: CreateWallet :one
INSERT INTO wallets (
		id,
		customer_id,
		ledger_id,
		currency,
		ledger_account_id
) VALUES (
		$1, $2, $3, $4, $5
)
ON CONFLICT (customer_id, ledger_id, currency)
DO UPDATE SET 
		customer_id = EXCLUDED.customer_id
RETURNING id, customer_id, ledger_id, currency, ledger_account_id;

-- name: GetWallet :one
SELECT id, customer_id, ledger_id, currency, ledger_account_id
FROM wallets
WHERE id = $1;
