# Implementation Notes

## What works now

- Go 1.22 service using only the standard library (`net/http`, `encoding/json`, `sync`).
- In-memory FIFO queue guarded by a mutex.
- `POST /queue` accepts `{"player":"Alice","elo":1450}`; duplicate names return `409`.
- `DELETE /queue?player=Alice` removes a queued player.
- `GET /queue` returns the current queue.
- `GET /match?size=10` atomically removes up to `size` players and returns two teams
  balanced by Elo with the minimal rating difference. The balancer is exact for up to
  24 players (enumeration of equal-size partitions) and uses a deterministic greedy
  fallback above that.
- `GET /health` returns service status and queue depth.
- Unit tests cover the balancer, duplicate joins, minimum match size, and queue removal.

## What is intentionally not here yet

- No Redis, MySQL, gRPC, server allocator, backfill, or heartbeat handling.
- Queue state is lost on restart.
- Team size is derived from the players taken (floor/ceil split), not from a fixed game mode.

## Next 5 steps (from the README)

1. Add player states (`IDLE`, `QUEUED`, `MATCHED`, `IN_GAME`) and idempotency keys with a Redis `SETNX` lock.
2. Add Elo updates (K-factor) and append-only match history in MySQL.
3. Add the gRPC `MatchService` (`AssignServer`, `ReportResult`, `Backfill`) and a warm backend pool.
4. Add disconnect detection/backfill and a heartbeat endpoint for game servers.
5. Add Prometheus metrics for queue depth, wait-time p50/p99, and match fill rate.

## Build

```bash
go build -o matchmaking .
```

## Test

```bash
go test ./...
```

## Run

```bash
go run .
```

Then, in another terminal:

```bash
curl -s -X POST localhost:8080/queue -H 'Content-Type: application/json' -d '{"player":"Alice","elo":1450}'
curl -s -X POST localhost:8080/queue -H 'Content-Type: application/json' -d '{"player":"Bob","elo":1500}'
curl -s -X POST localhost:8080/queue -H 'Content-Type: application/json' -d '{"player":"Cara","elo":2300}'
curl -s -X POST localhost:8080/queue -H 'Content-Type: application/json' -d '{"player":"Dan","elo":2350}'
curl -s 'localhost:8080/match?size=4'
```

`PORT` changes the listen port (default `8080`).
