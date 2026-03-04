package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/zachlefevre/ledger/backend/internal/domain"
)

var ErrUnbalanced = errors.New("journal entry line items do not sum to zero")

type EntryStore struct {
	db *sql.DB
}

func NewEntryStore(db *sql.DB) *EntryStore {
	return &EntryStore{db: db}
}

type CreateEntryInput struct {
	Description string
	LineItems   []CreateLineItemInput
}

type CreateLineItemInput struct {
	AccountID   uuid.UUID
	AmountCents int64
}

func (s *EntryStore) Create(ctx context.Context, input CreateEntryInput) (*domain.JournalEntry, error) {
	if len(input.LineItems) < 2 {
		return nil, errors.New("journal entry requires at least 2 line items")
	}

	var sum int64
	for _, li := range input.LineItems {
		sum += li.AmountCents
	}
	if sum != 0 {
		return nil, ErrUnbalanced
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	entry := &domain.JournalEntry{}
	err = tx.QueryRowContext(ctx,
		`INSERT INTO journal_entries (description) VALUES ($1)
		 RETURNING id, description, posted_at, created_at`,
		input.Description,
	).Scan(&entry.ID, &entry.Description, &entry.PostedAt, &entry.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert entry: %w", err)
	}

	for _, li := range input.LineItems {
		item := domain.LineItem{}
		err = tx.QueryRowContext(ctx,
			`INSERT INTO line_items (journal_entry_id, account_id, amount_cents)
			 VALUES ($1, $2, $3)
			 RETURNING id, journal_entry_id, account_id, amount_cents, created_at`,
			entry.ID, li.AccountID, li.AmountCents,
		).Scan(&item.ID, &item.JournalEntryID, &item.AccountID, &item.AmountCents, &item.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("insert line item: %w", err)
		}
		entry.LineItems = append(entry.LineItems, item)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return entry, nil
}

func (s *EntryStore) List(ctx context.Context) ([]domain.JournalEntry, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, description, posted_at, created_at FROM journal_entries ORDER BY posted_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}
	defer rows.Close()

	var entries []domain.JournalEntry
	for rows.Next() {
		var e domain.JournalEntry
		if err := rows.Scan(&e.ID, &e.Description, &e.PostedAt, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan entry: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range entries {
		items, err := s.getLineItems(ctx, entries[i].ID)
		if err != nil {
			return nil, err
		}
		entries[i].LineItems = items
	}
	return entries, nil
}

func (s *EntryStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.JournalEntry, error) {
	e := &domain.JournalEntry{}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, description, posted_at, created_at FROM journal_entries WHERE id = $1`, id,
	).Scan(&e.ID, &e.Description, &e.PostedAt, &e.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get entry: %w", err)
	}
	items, err := s.getLineItems(ctx, e.ID)
	if err != nil {
		return nil, err
	}
	e.LineItems = items
	return e, nil
}

func (s *EntryStore) getLineItems(ctx context.Context, entryID uuid.UUID) ([]domain.LineItem, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, journal_entry_id, account_id, amount_cents, created_at
		 FROM line_items WHERE journal_entry_id = $1 ORDER BY created_at`, entryID)
	if err != nil {
		return nil, fmt.Errorf("get line items: %w", err)
	}
	defer rows.Close()

	var items []domain.LineItem
	for rows.Next() {
		var li domain.LineItem
		if err := rows.Scan(&li.ID, &li.JournalEntryID, &li.AccountID, &li.AmountCents, &li.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan line item: %w", err)
		}
		items = append(items, li)
	}
	return items, rows.Err()
}
