# Master-Slave DB Architecture with Go

PostgreSQL master-slave streaming replication via Docker Compose, with a Go HTTP service that routes writes to the master and reads from two slaves in round-robin.

## Architecture

```
Client → Go API (gorilla/mux) → POST /api/items → Master (write)
                              → GET /api/items  → Slave-1 or Slave-2 (round-robin)
                                            ↑
                                      streaming replication from Master
```

## Quick Start

```bash
# Start the master-slave stack
docker compose up --build

# Verify health
curl http://localhost:8080/api/health

# Create an item (writes to master)
curl -X POST http://localhost:8080/api/items \
  -H "Content-Type: application/json" \
  -d '{"name":"hello","description":"world"}'

# List items (reads from slave, round-robin)
curl http://localhost:8080/api/items
```

## Run Tests

```bash
cd app
go test ./...
```

## Single-DB Baseline (for benchmarking)

```bash
docker compose -f docker-compose.single.yml up --build
```

## Benchmarking

Prerequisites: [k6](https://k6.io/docs/getting-started/installation/)

```bash
# Run against master-slave stack
cd benchmarks
./run-benchmark.sh

# Run against single-DB baseline
BASE_URL=http://localhost:8081 ./run-benchmark.sh
```

The default load is tuned for a typical dev machine (20 VUs). Increase VUs if you have CPU headroom:

```bash
VUS=50 make benchmark
```

Compare throughput and latency between the two to see the read-scaling benefit.

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `MASTER_DSN` | `postgres://appuser:apppass@db-master:5432/appdb?sslmode=disable` | Master DB connection string |
| `SLAVE1_DSN` | `postgres://appuser:apppass@db-slave-1:5432/appdb?sslmode=disable` | First slave connection string |
| `SLAVE2_DSN` | `postgres://appuser:apppass@db-slave-2:5432/appdb?sslmode=disable` | Second slave connection string |
| `HTTP_PORT` | `8080` | Server port |
| `DB_MAX_OPEN_CONNS` | `25` | Max concurrent connections per pool |
| `DB_MAX_IDLE_CONNS` | `10` | Max idle connections kept in pool |
| `DB_CONN_MAX_LIFETIME` | `5m` | Max lifetime of a single connection (Go duration format) |

## Check Replication Lag

```sql
-- On the master
SELECT application_name, state,
       pg_size_pretty(pg_wal_lsn_diff(pg_current_wal_lsn(), replay_lsn)) AS lag_bytes,
       EXTRACT(EPOCH FROM (now() - pg_last_xact_replay_timestamp())) AS lag_seconds
FROM pg_stat_replication;
```

```bash
# Connect to master
docker exec -it db-master psql -U postgres -c "
SELECT application_name, state,
       pg_size_pretty(pg_wal_lsn_diff(pg_current_wal_lsn(), replay_lsn)) AS lag_bytes,
       EXTRACT(EPOCH FROM (now() - pg_last_xact_replay_timestamp())) AS lag_seconds
FROM pg_stat_replication;
"
```

## Replication Lag & Mitigation

Replication lag is the delay between a write on the master and its appearance on a slave. In asynchronous streaming replication, this is non-zero by design.

### Why Lag Happens

1. **Network latency** — WAL records must travel over the network
2. **WAL write on slave** — slave must write WAL to disk before replaying
3. **Slave CPU** — replaying WAL competes with serving read queries
4. **Large transactions** — a big transaction blocks replay until it commits on the master
5. **Conflicts** — long-running queries on a slave can block WAL replay

### How to Reduce Lag

| Method | What It Does | Trade-off |
|--------|-------------|-----------|
| `synchronous_commit = remote_write` | Master waits until replica has written WAL to disk | Higher write latency, reduced data loss |
| `synchronous_commit = remote_apply` | Master waits until replica has applied the change | Highest write latency, zero visible lag |
| `synchronous_standby_names` | Designate specific replicas as synchronous | Write stalls if synchronous replica dies |
| `hot_standby_feedback = on` | Prevents vacuum conflicts on slave | Slight master bloat risk |
| `wal_keep_size` increase | Keep more WAL so slow replicas don't fall off | More disk usage on master |
| Faster network/storage | Reduce WAL transfer and replay time | Infrastructure cost |
| Session pinning | Route reads from the same session to master temporarily | Application complexity |
| Caching (Redis) | Reduce read pressure on slaves | Additional infra, cache invalidation |
| Break large transactions into batches | WAL replay can proceed incrementally | Application changes |

### Observing the Effect

Run the benchmark with different lag configurations:

```bash
# Default async (some lag under write load)
docker compose up --build

# Synchronous commit (remote_apply — near zero lag, higher write latency)
POSTGRES_OPTIONS="-c synchronous_commit=remote_apply" docker compose up --build
```

## Project Layout

```
.
├── docker-compose.yml          # master + 2 slaves + app
├── docker-compose.single.yml   # single DB baseline
├── master/
│   ├── Dockerfile
│   ├── postgresql.conf
│   ├── pg_hba.conf
│   └── init/01-init.sql
├── slave/
│   ├── Dockerfile
│   └── setup-slave.sh
├── app/
│   ├── Dockerfile
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── config/config.go
│       ├── db/router.go
│       ├── models/item.go
│       └── handlers/
│           ├── items.go
│           └── items_test.go
├── benchmarks/
│   ├── load-test.js
│   └── run-benchmark.sh
└── README.md
```
