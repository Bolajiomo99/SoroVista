# SoroVista

**A contract explorer for the Stellar/Soroban network.**

SoroVista is a browsable UI and read-only API for exploring Soroban contracts and their decoded events. Search for a contract, browse its activity in reverse-chronological order, and inspect any event's decoded topics and value — all through a lightweight, self-hostable web interface.

## Why SoroVista exists

Stellar's general-purpose explorers are built around transactions and payments; decoded **contract event** data — what a Soroban contract emitted, with human-readable topics and values — is hard to browse. SoroVista fills that gap: point it at a network (or at a [SoroTrail](https://github.com/sorotrail/SoroTrail) instance) and get a focused, searchable window into contract activity.

For example, `GET /api/events/0016880389704384512-0000000003` returns a decoded event instead of raw XDR:

```json
{
  "id": "0016880389704384512-0000000003",
  "contract_id": "CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC",
  "ledger": 3930272,
  "type": "contract",
  "tx_hash": "bcd19d1ae7ca70115c19a5098652b242e5c98c9f2ed9355f07433f99d84920dd",
  "in_successful_call": true,
  "topics": [
    {"symbol": "fee"},
    {"address": "GDS2XSFBG5KQ3G3UNGSA6EX6E4OS3CSBS3NHFS7AGWZP67KD7T46HQJH"}
  ],
  "value": {"i128": "26039"}
}
```

- **Two operating modes** — index events itself by polling Stellar RPC directly (standalone), or read from an existing SoroTrail indexer's API for deeper history (upstream)
- **Readable by default** — events are decoded from XDR into structured, browsable data, not raw ScVals
- **Searchable** — find a contract by ID, or jump straight to an event by its id
- **Self-hostable** — one `docker compose up` runs the full stack in standalone mode
- **Read-only, low-risk** — no mutation API, nothing to secure beyond normal hosting hygiene

## How it works at a glance

```
                    ┌───────────────────────────────┐
 Stellar RPC ──┐    │            SoroVista           │
 (standalone)  ├───▶│  EventSource ──▶ Decode ──▶    │──▶  Web UI (htmx)
 SoroTrail API ┘    │       │                Store    │──▶  JSON API
 (upstream)         │       └── (standalone only) ────│
                    └───────────────────────────────┘
```

An `EventSource` abstraction picks up events either by polling the RPC itself or by reading from a SoroTrail instance, decodes them into readable form, and serves them through both a server-rendered web UI and a plain JSON API.

For example, with the standalone stack running (`docker compose up -d`), `/readyz` reports the active source and the same decoded event is served as both JSON and HTML:

```bash
curl -s http://localhost:8080/readyz
curl -s 'http://localhost:8080/api/events/0016880389704384512-0000000003'
curl -s 'http://localhost:8080/events/0016880389704384512-0000000003'
```

## Where to go next

- **[Quickstart](getting-started/quickstart.md)** — browsing a contract in a few minutes
- **[Operating modes](concepts/operating-modes.md)** — standalone vs upstream, and when to use which
- **[Architecture](concepts/architecture.md)** — how the pieces fit together
- **[REST API reference](reference/api.md)** — every endpoint with examples
- **[Contributing](contributing.md)** — SoroVista is built to be extended

For example, the Quickstart takes you from starting the standalone stack to browsing a contract in two commands:

```bash
docker compose up -d
curl 'http://localhost:8080/api/contracts/CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC'
```

## Project links

- Source: [github.com/sorotrail/SoroVista](https://github.com/sorotrail)
- Issues & contribution opportunities: [GitHub Issues](https://github.com/sorotrail)
- Sister projects, same org: **SoroTrail** (indexes events) and **SoroBeacon** (alerts on them) — SoroVista is the third leg: explores them.

For example, clone the source repo to get started locally:

```bash
git clone https://github.com/sorotrail/SoroVista.git
cd SoroVista
```

SoroVista is licensed under Apache-2.0.
