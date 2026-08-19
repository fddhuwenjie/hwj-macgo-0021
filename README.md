# hwj-macgo-0021

Approval round evidence chain engine.

## Purpose

Manage proposals, revisions, approval rounds, participants and decisions. Each round must freeze the proposal summary and participant set. Late decisions from an old round must not enter a new round. Withdrawal or failed decisions cannot create a partial approval state. The project provides current blockers, historical round differences and a stable pending list.

## Hard constraints

- Offline Go core. No external database, message queue or network service is required for core testing.
- Local filesystem is the only persistence dependency.
- All requests propagate context.
- Repository transactions expose work copies, compare versions before commit, roll back on failure, and return batch partial failure results.
- Journal records have version, length, sequence and checksum. Tail corruption may be truncated to the last legal boundary. Mid-segment corruption must fail explicitly.
- Recovery uses atomic snapshots, snapshot rotation and sequential replay.
- Optimistic locking protects persistent updates.
- Time decisions use an injectable clock.
- Queries filter and derive over the complete collection first, then stable sort and paginate. Equal sort keys fall back to entity identity.
- Batch commands return per-item success or failure.
- All state changes, rejection reasons, idempotent hits and recovery actions write structured audit events.

## Layout

| Package or directory | Responsibility |
| --- | --- |
| `cmd` | Executable entrypoints, configuration assembly and offline self-check. |
| `domain` | Aggregates, value objects, state machines, cross-entity invariants and domain errors. |
| `application` | Use case orchestration, transaction boundaries, idempotency and batch partial failures. |
| `repository` | Repository interfaces, local implementation, optimistic locking and deep-copy isolation. |
| `journal` | Versioned, length-prefixed, checksummed write-ahead log. |
| `recovery` | Snapshot rotation, log replay, safe truncation and recovery validation. |
| `scheduler` | Background tasks, cancellation, timeout, retry and backoff. |
| `query` | Filtering, stable sorting, pagination and derived queries. |
| `audit` | Audit events, hash chain and export verification. |
| `internal/clockidcodec` | Clock, identifier, encoding and shared base constraints. |
| `transport/http` | Real core API, unified JSON errors and health checks. |

## Quick start

```
go build ./...
go run ./cmd/selfcheck -data-dir ./hwj-data
go run ./cmd/server
```

Default server address is `:8080`. Override with `HWJ_ADDR`. Data directory is `./hwj-data`. Override with `HWJ_DATA_DIR`.

## HTTP endpoints

| Endpoint | Description |
| --- | --- |
| `/healthz` | Liveness probe. |
| `/readyz` | Readiness probe using data directory self-check. |
| `/` | Small HTML page confirming the service is running. |

## Validation

```
go test ./...
go test -race ./...
go vet ./...
go build ./...
go run ./cmd/selfcheck
```

## Acceptance focus

- Legal and illegal state transitions.
- At least four-step end-to-end business chains.
- Idempotent replay, transaction rollback and batch partial failure.
- Context cancellation and error identity.
- Optimistic lock, deep copy, journal corruption and snapshot recovery.
- Race-free shared memory verified by `go test -race`.
- Linux amd64 and linux arm64 Docker builds without network access.
