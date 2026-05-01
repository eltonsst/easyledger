# EasyLedger

EasyLedger is a small learning project for practicing idiomatic Go through a ledger-shaped service.

It is intentionally modest: the point is to explore Go package boundaries, explicit wiring, interfaces, HTTP handlers, database access, migrations, client adapters, and long-running workers.

## What This Covers

- `chi` HTTP routing
- `sqlc` generated Postgres queries
- `pgx` connection pooling
- `golang-migrate` schema migrations
- TigerBeetle client adapter for wallet account creation
- Redpanda/Kafka consumer loop with `segmentio/kafka-go`
- `context.Context` driven shutdown
- consumer-owned interfaces and explicit `main.go` wiring

## Project Shape

```text
cmd/easyledger/              application wiring
db/migrations/               SQL migrations
db/query/                    sqlc queries
internal/httpapi/            HTTP handlers and router
internal/kafkaconsumer/      Redpanda/Kafka consumer worker
internal/platform/           config and logging
internal/postgresstore/      Postgres/sqlc adapter
internal/tigerbeetleledger/  TigerBeetle adapter
internal/wallet/             wallet use case and domain types
```

## Requirements

- Go
- Docker / Docker Compose
- `sqlc` if you change SQL queries

Install `sqlc` if needed:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

## First Run

TigerBeetle needs a local data file before the service can start:

```bash
mkdir -p data/tigerbeetle

docker run --rm \
  --security-opt seccomp=unconfined \
  -v "$PWD/data/tigerbeetle:/data" \
  ghcr.io/tigerbeetle/tigerbeetle \
  format --cluster=0 --replica=0 --replica-count=1 --development /data/0_0.tigerbeetle
```

Start dependencies:

```bash
docker compose up -d
```

Run the app:

```bash
go run ./cmd/easyledger
```

## Try It

Create a wallet:

```bash
curl -i localhost:8080/wallets \
  -H 'content-type: application/json' \
  -d '{"customer_id":"cust-123","ledger_id":"ledger-1","currency":"EUR"}'
```

Read it back:

```bash
curl -i localhost:8080/wallets/wallet-cust-123-ledger-1-EUR
```

Produce a deposit message through Redpanda:

```bash
docker compose exec redpanda rpk topic produce deposits
```

Then paste:

```json
{"id":"1001","wallet_id":"wallet-cust-123-ledger-1-EUR","amount":100,"currency":"EUR"}
```

The current consumer logs deposit messages; it does not yet apply deposit business logic.

## Configuration

Configuration is environment-variable based:

```text
HTTP_ADDR              default :8080
DATABASE_URL           default postgres://postgres:postgres@localhost:5432/ledger?sslmode=disable
TIGERBEETLE_ADDRESS    default 3000
KAFKA_BROKER           default localhost:9092
KAFKA_DEPOSIT_TOPIC    default deposits
KAFKA_GROUP_ID         default easyledger
```

## Development

Regenerate sqlc code after changing SQL:

```bash
sqlc generate
```

Compile all packages without running integration tests:

```bash
go test ./... -run '^$'
```

Run all tests:

```bash
go test ./...
```

Some tests require Docker because they use Testcontainers.

## Notes

This repository is a learning artifact, not a production ledger. Several choices are deliberately simple so the code stays useful for studying Go idioms.
