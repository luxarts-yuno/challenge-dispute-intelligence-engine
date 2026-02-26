# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go backend challenge: **NovaMart's Dispute Intelligence Engine**. The goal is to build a backend service that ingests transaction/chargeback data, analyzes dispute patterns, scores winnability, and exposes APIs for the operations team to prioritize which chargebacks to fight.

## Language & Tooling

- **Language**: Go (SDK at `/usr/local/go`)
- **IDE**: GoLand

### Common Commands

```bash
# Run the service
go run ./cmd/...

# Build
go build ./...

# Run all tests
go test ./...

# Run a single test or package
go test ./internal/scoring/...
go test -run TestWinnabilityScore ./internal/scoring/...

# Run tests with coverage
go test -cover ./...

# Lint (install golangci-lint if not present)
golangci-lint run

# Format
gofmt -w .
# or
go fmt ./...

# Tidy dependencies
go mod tidy
```

## Domain Knowledge

### Reason Codes

| Code | Meaning           | Winnability |
|------|-------------------|-------------|
| F    | Fraud             | Hard unless 3DS/delivery proof |
| NR   | Not Received      | Winnable with tracking/signature |
| NAD  | Not As Described  | Winnable with photos/CS transcript |
| D    | Duplicate         | Winnable with separate order IDs |
| CNP  | Credit Not Processed | Winnable with refund transaction ID |
| U    | Unrecognized      | Low — customer just doesn't recognize descriptor |

### Winnability Score (0–100)

Factors to weight:
- **Days remaining** before dispute deadline (7–10 days from notification date)
- **Reason code** base score (some codes are more winnable by nature)
- **Evidence present**: delivery confirmation (60% of cases), customer service notes (40%), etc.
- **Transaction amount**: higher amounts justify more effort (score boost)

### Priority Queue Ordering

Balance three competing signals:
1. Winnability score
2. Financial impact (transaction amount in USD equivalent)
3. Urgency (days until deadline — closer = higher priority)

### Countries & Currencies

- Brazil → BRL
- Colombia → COP
- Mexico → MXN
- Amounts stored as USD equivalent for comparison

### Evidence Recommendations by Reason Code

- **F**: delivery confirmation, 3DS auth logs, IP match to billing address
- **NR**: tracking number, delivery signature, carrier confirmation
- **NAD**: product photos, return policy acknowledgment, CS transcript
- **CNP**: refund transaction ID, refund date, bank confirmation
- **D**: proof of separate orders (different order IDs)
- **U**: merchant descriptor explanation, purchase confirmation email

## Expected Architecture

The service is greenfield — use idiomatic Go structure:

```
cmd/
  server/         # main entrypoint, wires everything up
internal/
  domain/         # core types: Transaction, Chargeback, ReasonCode, Evidence
  scoring/        # winnability score calculation logic
  priority/       # priority queue ordering logic
  analysis/       # pattern analysis (reason code stats, time-based patterns)
  evidence/       # evidence recommendation engine
  fraud/          # (stretch) fraud pattern detection
  simulation/     # (stretch) financial impact simulation
  repository/     # data access layer (in-memory or DB)
  handler/        # HTTP handlers
  middleware/      # logging, error handling
scripts/
  seed/           # test data generator (500+ transactions, 50+ chargebacks)
```

### API Surface

| Method | Path | Description |
|--------|------|-------------|
| GET | `/chargebacks` | Priority-ordered queue with filtering |
| GET | `/chargebacks/:id` | Single chargeback detail + evidence recommendations |
| GET | `/analysis` | Aggregate stats (reason codes, countries, time patterns) |
| GET | `/simulation` | (stretch) Financial impact of different strategies |

Query params for `/chargebacks`: `reason_code`, `country`, `date_from`, `date_to`, `sort_by`, `page`, `limit`

### Test Dataset Requirements

- **Transactions**: 500+, spanning 90 days, countries BR/CO/MX, amounts $10–$2000 USD, categories: Electronics/Accessories/Home Goods
- **Chargebacks**: 50+, ~10% dispute rate, reason code distribution: F=30%, NR=25%, NAD=20%, D=10%, CNP=10%, U=5%
- Deadline: 7–10 days after dispute date
- Evidence presence: delivery confirmation ~60%, CS notes ~40%
