CREATE TABLE IF NOT EXISTS plaid_transactions (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plaid_item_id        UUID NOT NULL REFERENCES plaid_items(id),
    plaid_transaction_id TEXT NOT NULL UNIQUE,
    journal_entry_id     UUID REFERENCES journal_entries(id),
    amount_cents         BIGINT NOT NULL,
    description          TEXT NOT NULL,
    category             TEXT NOT NULL DEFAULT '',
    posted_at            TIMESTAMPTZ NOT NULL,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_plaid_txns_item ON plaid_transactions(plaid_item_id);
CREATE INDEX IF NOT EXISTS idx_plaid_txns_entry ON plaid_transactions(journal_entry_id);
