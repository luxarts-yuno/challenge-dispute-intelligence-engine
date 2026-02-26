# challenge-dispute-intelligence-engine

Active
BACKEND
The Chargeback Crisis: Build NovaMart's Dispute Intelligence Engine
The Situation
NovaMart, a fast-growing electronics marketplace operating across Brazil, Colombia, and Mexico, is facing a serious problem. In the last quarter, their chargeback rate spiked from 0.4% to 1.8% — dangerously close to the 2% threshold where payment processors start imposing fines or even terminate merchant accounts.

Their operations director, Sofia, discovered the issue runs deeper than fraud. Customers are initiating chargebacks for legitimate orders because:

They don't recognize the descriptor on their credit card statement
They returned an item but the refund was slow, so they disputed instead
They received a partial shipment and didn't realize it was split into two deliveries
They were confused about currency conversion (charged in USD but expected BRL/COP/MXN)
The worst part? NovaMart has evidence to fight 60-70% of these disputes (delivery confirmations, customer service transcripts, return tracking), but they're manually processing them in spreadsheets. By the time they gather evidence, they've missed the dispute response deadline (typically 7-10 days from notification), and they automatically lose.

Your mission: Build a backend system that ingests transaction and chargeback data, analyzes dispute patterns, and helps NovaMart prioritize which chargebacks to fight and when to act.

Domain Background: Understanding Chargebacks
If you're new to payments, here's what you need to know:

What is a Chargeback?
A chargeback is a forced reversal of a card payment initiated by the customer through their bank (the issuer). Unlike a refund (which the merchant processes voluntarily), a chargeback is an involuntary dispute that bypasses the merchant entirely.

When a chargeback happens:

The customer contacts their bank claiming the charge was fraudulent, unauthorized, or the product/service wasn't delivered as promised
The issuing bank (customer's bank) immediately reverses the payment and notifies the acquiring bank (merchant's bank)
The merchant receives a chargeback notification with a reason code explaining why (e.g., "fraud", "product not received", "product not as described", "duplicate processing")
The merchant has a dispute deadline (typically 7-10 days) to submit evidence proving the transaction was legitimate
If the merchant wins, they get the money back; if they lose or miss the deadline, they lose the funds AND pay a chargeback fee ($15-$100 per dispute)
Why Do Chargebacks Matter?
Direct financial loss: Lost revenue + chargeback fees + operational costs
Reputation damage: High chargeback rates (>1%) signal risk to payment processors
Account termination risk: Most processors terminate merchants exceeding 2% chargeback rate
Category restrictions: Processors may categorize you as "high-risk" and increase fees
Common Reason Codes (simplified for this challenge)
Fraud (Code F): "I didn't make this purchase" or "My card was stolen"
Not Received (Code NR): "I never got the product"
Not As Described (Code NAD): "The product was broken/wrong/fake"
Duplicate (Code D): "I was charged twice for the same thing"
Credit Not Processed (Code CNP): "I returned it but never got a refund"
Unrecognized (Code U): "I don't recognize this charge on my statement"
Winnable vs. Unwinnable Disputes
Some chargebacks are winnable if you have strong evidence:

Fraud: If you have proof of delivery to the cardholder's address, 3DS authentication, or customer communication acknowledging receipt
Not Received: Delivery confirmation with signature, tracking showing "delivered"
Not As Described: Photos of the product, return policy acknowledgment, customer service resolution
Duplicate: Proof that charges were for separate orders with different order IDs
Credit Not Processed: Refund was issued (show transaction ID and date)
Some are much harder to win:

True fraud (card was genuinely stolen)
Friendly fraud where the customer is lying but you lack ironclad proof
Cases where you actually DID fail to deliver or refund
Functional Requirements
Build a backend service that provides the following capabilities:

1. Chargeback Analysis & Risk Scoring
   The system should ingest a dataset of transactions and associated chargebacks, then analyze patterns to help NovaMart understand:

Which reason codes are most common in their disputes
Which products, categories, or price ranges generate the most chargebacks
Which countries or currencies correlate with higher dispute rates
Time-based patterns (e.g., disputes spike 30-45 days after purchase)
For each chargeback, calculate a winnability score (0-100) that estimates the likelihood of successfully disputing it, based on factors like:

Days remaining until the dispute deadline
Reason code (some are more winnable than others)
Whether evidence exists (delivery confirmation, customer service notes, etc.)
Transaction amount (higher amounts may warrant more effort)
2. Priority Queue API
   Expose an API that NovaMart's operations team can query to retrieve chargebacks ordered by priority. The prioritization logic should balance:

Winnability score: Focus on disputes you can actually win
Financial impact: Larger transaction amounts rank higher
Urgency: Disputes close to their deadline get top priority
The API should support filtering (by reason code, country, date range) and sorting options.

3. Evidence Recommendation Engine
   For a given chargeback, the system should recommend which types of evidence would be most effective based on the reason code. For example:

Fraud (F) → Recommend: delivery confirmation, 3DS authentication logs, IP address match to billing address
Not Received (NR) → Recommend: tracking number, delivery signature, carrier confirmation
Not As Described (NAD) → Recommend: product photos, return policy, customer service transcript
Credit Not Processed (CNP) → Recommend: refund transaction ID, refund date, bank confirmation
Stretch Goals
Time permitting (partial completion is expected and welcomed):

Stretch Goal A: Fraud Pattern Detection
Identify clusters of suspicious chargebacks that may indicate coordinated fraud, such as:

Multiple disputes from the same customer within a short time window
Multiple disputes for the same product SKU or category from different customers
Disputes from the same billing address or IP range
Flag these patterns in the API response.

Stretch Goal B: Financial Impact Simulation
Provide an endpoint that estimates the financial impact of different strategies:

"What if we fight all chargebacks with winnability > 70%?"
"What if we automatically refund all disputes under $50?"
Show projected recovery amounts, fees saved, and time investment required.
Test Data
Your solution will need realistic data to develop and demonstrate. Create or generate a test dataset that includes:

Transactions Dataset
At least 500 transactions spanning 90 days
Mix of countries: Brazil (BRL), Colombia (COP), Mexico (MXN)
Transaction amounts ranging from $10 to $2,000 USD equivalent
Product categories: Electronics, Accessories, Home Goods
Include: transaction ID, customer ID, amount, currency, country, product category, timestamp, delivery status
Chargebacks Dataset
At least 50 chargebacks linked to the transactions above (about 10% dispute rate for testing)
Distributed across reason codes: Fraud (30%), Not Received (25%), Not As Described (20%), Duplicate (10%), Credit Not Processed (10%), Unrecognized (5%)
Each chargeback should include: chargeback ID, linked transaction ID, reason code, dispute date, deadline date (7-10 days after dispute date)
Randomly assign whether evidence exists (delivery confirmation: 60% yes, customer service notes: 40% yes, etc.)
You can use AI tools, scripts, or mock data generators to create this dataset.

---

## Running the Service

### Prerequisites

- Go 1.22+

### 1. Generate test data

```bash
go run ./scripts/seed/
```

This generates two JSON files in `data/`:
- `data/transactions.json` — 500 transactions spanning 90 days across BR, CO and MX
- `data/chargebacks.json` — ~50 chargebacks with distributed reason codes and evidence

The seed uses a fixed random seed (`42`) so the output is deterministic.

### 2. Start the server

```bash
go run ./cmd/server/
```

The server starts on port `8080` by default. Override with the `PORT` environment variable:

```bash
PORT=9090 go run ./cmd/server/
```

### 3. Build binary

```bash
go build -o dispute-engine ./cmd/server/
./dispute-engine
```

---

## API Reference

All routes are prefixed with `/v1`.

### `GET /v1/chargebacks`

Returns the priority-ordered chargeback queue. Supports filtering, sorting and pagination.

**Query parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `reason_code` | string | Filter by reason code: `F`, `NR`, `NAD`, `D`, `CNP`, `U` |
| `country` | string | Filter by country: `BR`, `CO`, `MX` |
| `date_from` | string | Filter disputes on or after this date (`YYYY-MM-DD`) |
| `date_to` | string | Filter disputes on or before this date (`YYYY-MM-DD`) |
| `sort_by` | string | Sort order: `priority` (default), `winnability`, `amount`, `deadline` |
| `page` | int | Page number, default `1` |
| `limit` | int | Results per page, default `20`, max `100` |

**Example:**
```bash
curl "http://localhost:8080/v1/chargebacks?reason_code=F&country=MX&sort_by=amount&limit=5"
```

---

### `GET /v1/chargebacks/:id`

Returns a single chargeback with its winnability/priority scores, linked transaction, and a list of evidence recommendations tailored to its reason code.

**Example:**
```bash
curl http://localhost:8080/v1/chargebacks/CB-00001
```

---

### `GET /v1/analysis`

Returns aggregate statistics across all chargebacks:

- Total chargebacks and total USD at risk
- Average winnability score
- Reason code distribution (count, %, total amount)
- Top categories by dispute volume
- Country dispute rates
- Time patterns (days between purchase and dispute, bucketed)

**Example:**
```bash
curl http://localhost:8080/v1/analysis
```

---

### `GET /v1/fraud-patterns`

Detects clusters of suspicious chargebacks using two heuristics:

- **`repeated_customer`** — a single customer with 3 or more disputes within a 30-day window (severity: high)
- **`category_spike`** — a product category with 5 or more disputes from at least 3 different customers within a 14-day window (severity: medium)

**Example:**
```bash
curl http://localhost:8080/v1/fraud-patterns
```

---

### `POST /v1/simulation`

Estimates the financial impact of a dispute handling strategy.

**Strategies:**

| Strategy | Field | Description |
|----------|-------|-------------|
| `fight_above` | `threshold` (float) | Fight all chargebacks with `winnability_score >= threshold` |
| `refund_below` | `amount` (float) | Proactively refund all disputes where `transaction.amount <= amount` |

**Response fields:** `chargebacks_affected`, `projected_recovery_usd`, `fees_saved_usd`, `total_benefit_usd`, `estimated_win_rate_percent`.

**Examples:**
```bash
# Fight everything with winnability >= 70%
curl -X POST http://localhost:8080/v1/simulation \
  -H "Content-Type: application/json" \
  -d '{"strategy":"fight_above","threshold":70}'

# Auto-refund disputes under $50 to avoid chargeback fees
curl -X POST http://localhost:8080/v1/simulation \
  -H "Content-Type: application/json" \
  -d '{"strategy":"refund_below","amount":50}'
```

---

## Design Decisions

### Architecture

Standard Go layered architecture with clear separation of concerns:

```
domain      → plain types, no logic
repository  → in-memory storage, interface-driven
service     → all business logic
controller  → HTTP parsing and response serialization
middleware  → request logging and panic recovery
```

Interfaces are defined at each layer boundary, which makes unit testing straightforward without any mocking framework.

### Storage

In-memory maps (`map[string]*domain.T`). No external database is required to run the service. The data is loaded at startup from the JSON files generated by the seed script.

### Winnability Score (0–100)

Starts from a base score per reason code, then applies additive bonuses:

| Factor | Bonus |
|--------|-------|
| Base score (reason code) | 35–75 |
| `delivery_confirmation` | +15 |
| `three_ds_auth` | +20 |
| `tracking_number` present | +12 |
| `customer_service_notes` | +10 |
| `product_photos` | +10 |
| `refund_transaction_id` present | +20 |
| Transaction amount ≥ $1000 | +10 |
| Transaction amount ≥ $500 | +5 |
| Days left < 1 | −20 |
| Days left < 2 | −10 |
| Days left > 7 | +5 |

Score is clamped to `[0, 100]`.

### Priority Score

Composite score used to order the queue, balancing three signals:

```
priority = (winnability × 0.4) + (financial_impact × 0.3) + (urgency × 0.3)
```

- **Financial impact** is normalized as `amount / 2000 × 100`
- **Urgency** is `(10 − days_left) / 10 × 100`, clamped to `[0, 100]`

### Evidence Recommendations

A static map keyed by reason code returns a ranked list of evidence types (`high` / `medium` priority). The list is identical for all chargebacks of the same reason code — no ML, fully deterministic.

### Fraud Detection

Two heuristics implemented in `fraud_service.go`:

1. **Repeated customer** — uses a sliding-window cluster algorithm over dispute dates. Flags any customer with ≥ 3 disputes in a 30-day span.
2. **Category spike** — same algorithm with a 14-day window, ≥ 5 disputes, requiring ≥ 3 distinct customers to avoid flagging a single abusive user as a category-level pattern.

### Simulation

The `fight_above` strategy estimates revenue recovery as `amount × (winnability / 100)` per dispute, plus the avoided chargeback fee ($50 flat). The `refund_below` strategy counts only fee savings, since proactive refunds recover no revenue but eliminate the dispute cost.

### Seed Data

Generated deterministically with `math/rand` seed `42`. Dispute dates are calculated as a random offset (5–60 days) after the transaction timestamp, giving realistic time-pattern distributions visible in `GET /v1/analysis`.