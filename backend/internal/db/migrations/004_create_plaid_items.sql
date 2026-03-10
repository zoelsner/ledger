CREATE TABLE IF NOT EXISTS plaid_items (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id          TEXT NOT NULL UNIQUE,
    access_token     TEXT NOT NULL,
    institution_name TEXT NOT NULL DEFAULT '',
    cursor           TEXT NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
