# Matchmaking / Queue System

> **Status:** working implementation with tests where applicable. Notes: [IMPLEMENTATION.md](IMPLEMENTATION.md).

> **One-liner:** A standalone matchmaking service that pops players into lobbies, balances teams by Elo, allocates game servers, and backfills leavers — exposed over REST and gRPC.
> **Tier:** Custom Server Software
> **Difficulty:** ★★★★☆
> **Est. time:** 4 weeks part-time
> **Stack:** Java 21 + gRPC + REST (Javalin) + Redis + MySQL + Docker + ProtocolLib bridge

## Why this project

Big SMPs with minigame side-content (duels, 2v2 arenas, event queues) need a place *outside* the game server where players wait. Putting queue logic inside a Paper server means the queue dies when that server lags, and team balancing becomes a plugin-ordering nightmare. This project is a standalone Go-free, JVM-based service: clients POST to `/queue/join`, a matching engine forms lobbies on an Elo curve, and gRPC tells an allocator to spin up or reserve a Paper server for the match.

The interesting problems are the ones that break naive implementations. A player who disconnects mid-queue must not leave a phantom slot; a player who leaves a RUNNING match must trigger backfill within seconds or the match collapses; two simultaneous requests for the same player must not create duplicate queue entries (idempotency keys + Redis locks). Elo balancing itself is a small optimization — greedily partition a sorted lobby into two teams minimizing rating delta — but I implement it as a deterministic, tested function because unbalanced lobbies are what make players quit.

For a server owner, this proves I can build *backend* software, not just plugins: a stateful service with an API contract, concurrency control, metrics, and a failure story. Those are exactly the skills big SMPs need for their cross-server economy, auction house, and event systems — the same "shared service over N servers" shape as a matchmaking queue.

## Features

- [ ] REST endpoints: `POST /queue/join`, `DELETE /queue/leave`, `GET /queue/status/:id`
- [ ] gRPC `MatchService` with `AssignServer`, `ReportResult`, `Backfill` RPCs
- [ ] Queue engine with mode-based buckets (solo, duo, event) and MMR brackets
- [ ] Elo-based team balancing as a pure, unit-tested partition function
- [ ] Player state machine: IDLE → QUEUED → MATCHED → IN_GAME → (BACKFILL →) COMPLETE
- [ ] Idempotent join via client-generated `idempotencyKey` + Redis SETNX lock
- [ ] Server allocator that reserves a backend from a warm pool and releases it on match end
- [ ] Backfill: leaver slot refilled from queue within a configurable grace window
- [ ] Disconnect detection via heartbeat timeout → auto-dequeue / backfill trigger
- [ ] Rating persistence in MySQL with an append-only match history table
- [ ] Match result ingestion with anti-forgery: only the assigned backend can report
- [ ] Prometheus metrics: queue depth, wait time p50/p99, match fill rate

## Architecture

```mermaid
flowchart TD
    C[Game Client / Paper Bridge] -->|REST join/leave| API[Javalin REST API]
    C -->|gRPC AssignServer| GRPC[grpc MatchService]
    API --> Q[Matchmaking Engine]
    GRPC --> Q
    Q --> E[(Elo Balancer)]
    Q --> R[(Redis: queue + locks)]
    Q --> M[(MySQL: ratings + history)]
    Q --> A[Server Allocator]
    A --> S[Paper Backend Pool]
    S -->|heartbeat + result| GRPC
```

## Tech stack

| Layer | Choice | Why this one |
| --- | --- | --- |
| Language | Java 21 | Virtual threads make per-player blocking work cheap |
| RPC | gRPC 1.60 + protobuf | Typed contract for the allocator bridge; streaming for status |
| REST | Javalin 6 | Tiny, fast, enough for a queue API |
| Queue / locks | Redis 7 + Lettuce | Atomic ops (`ZADD`, `SETNX`) for race-free queue entries |
| Persistence | MySQL 8 + jOOQ | Ratings and history are relational by nature |
| In-game bridge | Paper plugin + ProtocolLib | Reads join/leave events and forwards over gRPC |
| Packaging | Docker Compose | One-command spin-up of service + Redis + MySQL |
| Observability | Micrometer + Prometheus | Queue depth and wait-time SLAs are first-class |

## Repository structure

```text
matchmaking-queue-system/
├── build.gradle.kts
├── README.md
├── proto/
│   └── match_service.proto
├── src/main/java/dev/portfolio/matchmaking/
│   ├── MatchmakingService.java
│   ├── api/
│   │   ├── RestApi.java
│   │   └── QueueController.java
│   ├── grpc/
│   │   └── MatchServiceImpl.java
│   ├── engine/
│   │   ├── QueueEngine.java
│   │   ├── PlayerState.java
│   │   └── EloBalancer.java
│   ├── allocator/
│   │   ├── ServerAllocator.java
│   │   └── BackendPool.java
│   └── store/
│       ├── RatingRepository.java
│       └── RedisQueueStore.java
├── bridge-plugin/
│   └── src/main/java/dev/portfolio/bridge/MatchBridgePlugin.java
├── docker-compose.yml
└── src/test/java/dev/portfolio/matchmaking/
    ├── EloBalancerTest.java
    └── QueueEngineConcurrencyTest.java
```

## Milestones

- [ ] Week 1: REST API + Redis-backed queue, player state machine, idempotent join/leave, unit tests
- [ ] Week 2: Elo balancer (greedy partition + K-factor updates), MySQL rating storage, match history
- [ ] Week 3: gRPC `MatchService`, server allocator with warm pool, Paper bridge plugin forwarding events
- [ ] Week 4: Backfill + heartbeat disconnect handling, Prometheus dashboards, Docker Compose, load test with 200 simulated clients

## Benchmarks & metrics

| Metric | Target | How to measure |
| --- | --- | --- |
| Queue join latency (p99) | < 25 ms REST response | JMeter/k6 run against staging, latency histogram |
| Time to form a 10-player lobby | < 5 s at 200 players in queue | Synthetic burst join, timestamp from 10th join to MATCHED |
| Backfill assignment latency | < 8 s from leaver disconnect to filled slot | Inject disconnect, measure until backfill RPC sent |
| Concurrent queued players | 1,000 with < 512 MB heap | Load test, watch RSS + GC in JFR |
| Elo balance quality | Mean team rating delta < 75 | Offline replay of 10k generated lobbies, distribution report |
| Duplicate-queue rate | 0 under 50 concurrent joins from same player | Concurrency test hammering join with one UUID |

## Demo & write-up plan

- Demo video: 10 bots join the queue and pop into a balanced lobby in under 5 seconds
- Demo video: one bot disconnects mid-match and gets backfilled from queue on camera
- Demo video: Grafana panel showing queue depth and wait-time p99 during a 200-player burst
- Demo video: two simultaneous join requests with one idempotency key → single queue entry
- Blog post: *"Why I Moved Matchmaking Out of the Game Server (and What Broke Instead)"*

## Hiring pitch

> I built a standalone matchmaking service — REST + gRPC, Elo team balancing, warm server allocation, and sub-8-second backfill — the kind of shared backend a big SMP needs for duels, events, and cross-server game modes. If you're extracting logic out of Paper plugins into real services, I've already done it.
