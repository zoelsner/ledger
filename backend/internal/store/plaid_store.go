package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/zachlefevre/ledger/backend/internal/domain"
)

type PlaidStore struct {
	db *sql.DB
}

func NewPlaidStore(db *sql.DB) *PlaidStore {
	return &PlaidStore{db: db}
}

func (s *PlaidStore) CreateItem(ctx context.Context, itemID, accessToken, institutionName string) (*domain.PlaidItem, error) {
	item := &domain.PlaidItem{}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO plaid_items (item_id, access_token, institution_name)
		 VALUES ($1, $2, $3)
		 RETURNING id, item_id, institution_name, created_at, updated_at`,
		itemID, accessToken, institutionName,
	).Scan(&item.ID, &item.ItemID, &item.InstitutionName, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create plaid item: %w", err)
	}
	return item, nil
}

func (s *PlaidStore) ListItems(ctx context.Context) ([]domain.PlaidItem, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, item_id, institution_name, created_at, updated_at
		 FROM plaid_items ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list plaid items: %w", err)
	}
	defer rows.Close()

	var items []domain.PlaidItem
	for rows.Next() {
		var item domain.PlaidItem
		if err := rows.Scan(&item.ID, &item.ItemID, &item.InstitutionName, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan plaid item: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *PlaidStore) GetItemWithToken(ctx context.Context, id uuid.UUID) (accessToken, cursor string, err error) {
	err = s.db.QueryRowContext(ctx,
		`SELECT access_token, cursor FROM plaid_items WHERE id = $1`, id,
	).Scan(&accessToken, &cursor)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", "", fmt.Errorf("plaid item not found")
		}
		return "", "", fmt.Errorf("get plaid item: %w", err)
	}
	return accessToken, cursor, nil
}

func (s *PlaidStore) UpdateItemCursor(ctx context.Context, id uuid.UUID, cursor string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE plaid_items SET cursor = $1, updated_at = now() WHERE id = $2`,
		cursor, id,
	)
	if err != nil {
		return fmt.Errorf("update plaid cursor: %w", err)
	}
	return nil
}

type CreatePlaidTransactionInput struct {
	PlaidItemID   uuid.UUID
	TransactionID string
	AmountCents   int64
	Description   string
	Category      string
	PostedAt      time.Time
}

func (s *PlaidStore) UpsertTransactions(ctx context.Context, inputs []CreatePlaidTransactionInput) ([]domain.PlaidTransaction, error) {
	var txns []domain.PlaidTransaction
	for _, in := range inputs {
		var txn domain.PlaidTransaction
		err := s.db.QueryRowContext(ctx,
			`INSERT INTO plaid_transactions (plaid_item_id, plaid_transaction_id, amount_cents, description, category, posted_at)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 ON CONFLICT (plaid_transaction_id) DO NOTHING
			 RETURNING id, plaid_item_id, plaid_transaction_id, journal_entry_id, amount_cents, description, category, posted_at, created_at`,
			in.PlaidItemID, in.TransactionID, in.AmountCents, in.Description, in.Category, in.PostedAt,
		).Scan(&txn.ID, &txn.PlaidItemID, &txn.PlaidTransactionID, &txn.JournalEntryID,
			&txn.AmountCents, &txn.Description, &txn.Category, &txn.PostedAt, &txn.CreatedAt)
		if err != nil {
			if err == sql.ErrNoRows {
				continue // already existed, skip
			}
			return nil, fmt.Errorf("upsert plaid txn: %w", err)
		}
		txns = append(txns, txn)
	}
	return txns, nil
}

func (s *PlaidStore) LinkTransactionToEntry(ctx context.Context, plaidTxnID, journalEntryID uuid.UUID) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE plaid_transactions SET journal_entry_id = $1 WHERE id = $2`,
		journalEntryID, plaidTxnID,
	)
	if err != nil {
		return fmt.Errorf("link plaid txn to entry: %w", err)
	}
	return nil
}

func (s *PlaidStore) ListTransactionsByItem(ctx context.Context, itemID uuid.UUID) ([]domain.PlaidTransaction, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, plaid_item_id, plaid_transaction_id, journal_entry_id, amount_cents, description, category, posted_at, created_at
		 FROM plaid_transactions WHERE plaid_item_id = $1 ORDER BY posted_at DESC`, itemID,
	)
	if err != nil {
		return nil, fmt.Errorf("list plaid txns: %w", err)
	}
	defer rows.Close()

	var txns []domain.PlaidTransaction
	for rows.Next() {
		var txn domain.PlaidTransaction
		if err := rows.Scan(&txn.ID, &txn.PlaidItemID, &txn.PlaidTransactionID, &txn.JournalEntryID,
			&txn.AmountCents, &txn.Description, &txn.Category, &txn.PostedAt, &txn.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan plaid txn: %w", err)
		}
		txns = append(txns, txn)
	}
	return txns, rows.Err()
}

// GetOrCreateAccount idempotently creates an account by name, returning its ID.
func (s *PlaidStore) GetOrCreateAccount(ctx context.Context, name string, accountType domain.AccountType) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.db.QueryRowContext(ctx,
		`SELECT id FROM accounts WHERE name = $1`, name,
	).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return uuid.Nil, fmt.Errorf("lookup account: %w", err)
	}

	err = s.db.QueryRowContext(ctx,
		`INSERT INTO accounts (name, type) VALUES ($1, $2) RETURNING id`,
		name, string(accountType),
	).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("create account: %w", err)
	}
	return id, nil
}
