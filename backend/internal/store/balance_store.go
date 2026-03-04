package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

type Balance struct {
	AccountID    uuid.UUID `json:"account_id"`
	AccountName  string    `json:"account_name"`
	AccountType  string    `json:"account_type"`
	BalanceCents int64     `json:"balance_cents"`
}

type BalanceStore struct {
	db *sql.DB
}

func NewBalanceStore(db *sql.DB) *BalanceStore {
	return &BalanceStore{db: db}
}

func (s *BalanceStore) GetAll(ctx context.Context) ([]Balance, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT a.id, a.name, a.type, COALESCE(SUM(li.amount_cents), 0)
		FROM accounts a
		LEFT JOIN line_items li ON li.account_id = a.id
		GROUP BY a.id, a.name, a.type
		ORDER BY a.type, a.name`)
	if err != nil {
		return nil, fmt.Errorf("get balances: %w", err)
	}
	defer rows.Close()

	var balances []Balance
	for rows.Next() {
		var b Balance
		if err := rows.Scan(&b.AccountID, &b.AccountName, &b.AccountType, &b.BalanceCents); err != nil {
			return nil, fmt.Errorf("scan balance: %w", err)
		}
		balances = append(balances, b)
	}
	return balances, rows.Err()
}

func (s *BalanceStore) GetByAccountID(ctx context.Context, id uuid.UUID) (*Balance, error) {
	b := &Balance{}
	err := s.db.QueryRowContext(ctx, `
		SELECT a.id, a.name, a.type, COALESCE(SUM(li.amount_cents), 0)
		FROM accounts a
		LEFT JOIN line_items li ON li.account_id = a.id
		WHERE a.id = $1
		GROUP BY a.id, a.name, a.type`, id,
	).Scan(&b.AccountID, &b.AccountName, &b.AccountType, &b.BalanceCents)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get balance: %w", err)
	}
	return b, nil
}
