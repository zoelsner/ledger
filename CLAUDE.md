# Personal Finance Ledger

## What This Is
A personal finance app built on real fintech infrastructure (double-entry ledger, Plaid, Stripe). Also a portfolio piece targeting Moment (moment.com), an a16z-backed fintech startup.

## Stack
- **Backend:** Go (REST API)
- **Frontend:** Next.js (TypeScript)
- **Database:** PostgreSQL
- **Integrations:** Plaid Sandbox, Stripe Test Mode
- **Deploy:** Railway (Go backend + Postgres), Vercel (Next.js frontend)

## Design Doc
Read `docs/plans/2026-03-03-personal-finance-ledger-design.md` for the full phased build plan.

## Phases
1. **Ledger Core** — Go API with double-entry accounting (chart of accounts, journal entries, balances)
2. **Bank Connection** — Plaid Sandbox integration (link accounts, sync transactions to ledger)
3. **Payments** — Stripe Test Mode (payment intents, webhooks, reconciliation)
4. **Dashboard** — Next.js frontend on Vercel (balances, transactions, cash flow)

## Learning Approach
Before each phase, create an interactive visual explainer (HTML diagram) that explains the fintech concepts, then implement. The user is a visual learner — diagrams before code.

## Development
```bash
# Backend (Go)
cd backend && go run ./cmd/server

# Frontend (Next.js)
cd frontend && npm run dev
```

## Key Conventions
- Use `amount_cents` (integer) for all money — never floats
- Every transaction must balance (sum of debits = sum of credits)
- UUID primary keys throughout
- RESTful API design
