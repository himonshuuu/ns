ns — Recursive DNS Name Server with Custom Database
====================================================

A full-featured recursive DNS resolver written in Go using `github.com/miekg/dns`.
Features a custom append-only log key-value store for zone records and response
caching.

## Features

- **Recursive resolution** — follows the DNS hierarchy from root servers down
  to authoritative nameservers
- **Authoritative zones** — serve local records from a custom database
- **Custom storage engine** — append-only log with in-memory hash index,
  CRC32 integrity checks, compaction
- **Response caching** — TTL-aware cache persisted to disk
- **UDP + TCP** — full protocol support with EDNS0
- **Config file** — JSON configuration for ports, timeouts, root servers

## Requirements

- Go 1.25+

## Build & Run

```bash
make build
sudo ./ns

# or with custom config
sudo ./ns -config ns.json -zones zones.json

# grant capability to avoid sudo
sudo setcap 'cap_net_bind_service=+ep' ./ns
./ns
```

## Configuration

Edit `ns.json`:

| Field           | Default       | Description                    |
|-----------------|---------------|--------------------------------|
| listen_addr     | `:53`         | UDP/TCP listen address         |
| db_path         | `ns.db`       | Custom database file path      |
| cache_ttl       | `3600`        | Default cache TTL in seconds   |
| root_servers    | 12 root IPs   | Root server addresses          |
| max_depth       | `12`          | Max recursion depth            |
| read_timeout    | `5`           | Upstream read timeout (s)      |
| write_timeout   | `5`           | Upstream write timeout (s)     |
| verbose         | `true`        | Enable debug logging           |

## Zone Records

Load authoritative records from `zones.json`:

```json
[
  { "name": "example.com.", "type": "A",   "ttl": 300, "data": "1.2.3.4" },
  { "name": "example.com.", "type": "MX",  "ttl": 3600, "data": "mail.example.com." },
  { "name": "www.example.com.", "type": "CNAME", "ttl": 300, "data": "example.com." }
]
```

Records loaded on startup are persisted in the custom database. Unmatched
queries are resolved recursively against the internet DNS hierarchy.

## Quick Test

```bash
dig @127.0.0.1 example.com A +short
dig @127.0.0.1 google.com A +short
dig @127.0.0.1 test.local A +short
```

## Project Layout

```
cmd/main.go              — Entry point
internal/
  config/config.go       — JSON config loader
  dns/
    handler.go           — DNS handler: db → cache → recursive resolver
    server.go            — UDP + TCP server lifecycle
  resolver/resolver.go   — Iterative recursive resolution engine
  storage/
    db.go                — Custom append-only log key-value store
    record.go            — DNS record CRUD operations
    cache.go             — TTL-based response cache
```

## Architecture

```
Client → dns.Server (UDP+TCP) → Handler.ServeDNS
                                  ├─ RecordStore (authoritative)
                                  ├─ Cache (TTL-aware)
                                  └─ Resolver (iterative recursion)
                                       └─ Root → TLD → Authoritative
```
