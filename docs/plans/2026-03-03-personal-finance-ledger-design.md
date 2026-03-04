# Personal Finance Ledger — Design Document

## Overview

A personal finance app built on real fintech infrastructure. Connect bank accounts, track transactions through a double-entry ledger, process payments, and visualize your finances — all built with the same tools and patterns used in production fintech systems.

**Primary goals:**
- Learn fintech infrastructure deeply (ledgers, Plaid, Stripe, payment rails)
- Build a portfolio piece that mirrors Moment's stack (Go + Next.js)
- Create something personally useful for tracking finances

**Target company:** Moment (moment.com) — a16z-backed fixed income infrastructure startup. This project demonstrates familiarity with their stack and domain.

## Stack

| Layer | Technology | Why |
|-------|-----------|-----|
| Backend API | Go | Moment's backend language. Clean, fast, great for financial systems |
| Frontend | Next.js (TypeScript) | Moment's frontend stack. Deployed on Vercel |
| Database | PostgreSQL | Industry standard for financial data. ACID compliance matters here |
| Bank Connectivity | Plaid (Sandbox) | Link accounts, pull transactions, verify identity |
| Payments | Stripe (Test Mode) | Accept/send money, webhook-driven reconciliation |
| Backend Hosting | Railway | Docker containers |
| Frontend Hosting | Vercel | Edge CDN, Moment's deployment platform |

## Architecture

```
┌─────────────────┐     ┌──────────────────┐     ┌─────────────┐
│   Next.js App   │────▶│   Go API Server  │────▶│  PostgreSQL  │
│   (Vercel)      │◀────│   (Railway)      │◀────│  (Railway)   │
└─────────────────┘     └──────┬───────────┘     └─────────────┘
                               │       │
                        ┌──────┴──┐ ┌──┴────────┐
                        │  Plaid  │ │  Stripe   │
                        │Sandbox  │ │ Test Mode │
                        └─────────┘ └───────────┘
```

## Phased Build

### Phase 1 — Ledger Core (Go)

**Concept:** Double-entry accounting — the foundation of all financial systems.

**What to build:**
- Chart of accounts (assets, liabilities, equity, income, expenses)
- Journal entry system (every transaction = debit + credit, always balanced)
- Account balance calculations (sum of all entries)
- REST API endpoints: create accounts, post entries, get balances
- Database schema with PostgreSQL

**Key learnings:** Why double-entry exists, how real financial systems model money movement, Go project structure.

**Deliverable:** A working ledger API you can POST transactions to and query balances from.

### Phase 2 — Bank Connection (Plaid Sandbox)

**Concept:** How apps connect to your bank — OAuth flows, token exchange, transaction syncing.

**What to build:**
- Plaid Link integration (frontend widget to connect bank accounts)
- Token exchange flow (public_token -> access_token)
- Transaction sync endpoint (pull transactions from Plaid)
- Auto-categorization and ledger entry creation

**Key learnings:** Plaid's API end-to-end, OAuth-style token flows, webhook-driven data sync.

**Deliverable:** Connect a sandbox bank account, see transactions flow into the ledger automatically.

### Phase 3 — Payments (Stripe Test Mode)

**Concept:** How money actually moves — payment intents, webhook verification, reconciliation.

**What to build:**
- Stripe payment intent creation
- Webhook endpoint for payment lifecycle events
- Payment to ledger entry reconciliation
- Refund handling

**Key learnings:** Stripe's payment flow, webhook security, ledger reconciliation, idempotency.

**Deliverable:** Process test payments, see them reconcile in the ledger with correct debits/credits.

### Phase 4 — Dashboard (Next.js)

**Concept:** Visualizing financial data.

**What to build:**
- Account overview with balances
- Transaction feed with search and filters
- Cash flow visualization
- Connected accounts management (Plaid)
- Payment history (Stripe)

**Key learnings:** Next.js app router, Vercel deployment, data-dense financial UIs.

**Deliverable:** A polished dashboard showing the complete financial picture.

## Learning Approach

Before each phase, create a visual explainer diagram (interactive HTML) showing how the system works conceptually, then build it.

## Starting Schema (Phase 1)

```sql
CREATE TABLE accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('asset', 'liability', 'equity', 'income', 'expense')),
    currency TEXT NOT NULL DEFAULT 'USD',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE journal_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    description TEXT NOT NULL,
    posted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE line_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    journal_entry_id UUID NOT NULL REFERENCES journal_entries(id),
    account_id UUID NOT NULL REFERENCES accounts(id),
    amount_cents BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

## API Design (Phase 1)

```
POST   /api/accounts          -- Create account
GET    /api/accounts           -- List accounts with balances
GET    /api/accounts/:id       -- Get account detail
POST   /api/entries            -- Create journal entry (with line items)
GET    /api/entries            -- List journal entries
GET    /api/entries/:id        -- Get entry detail
GET    /api/balances           -- Get all account balances
```

## Non-Goals (for now)

- Multi-currency support beyond USD
- User authentication / multi-tenant
- Mobile app
- Real bank connections (sandbox only)
- Real money movement (test mode only)
