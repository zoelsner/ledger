package domain

import (
	"time"

	"github.com/google/uuid"
)

type PlaidItem struct {
	ID              uuid.UUID `json:"id"`
	ItemID          string    `json:"item_id"`
	InstitutionName string    `json:"institution_name"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type PlaidTransaction struct {
	ID                 uuid.UUID  `json:"id"`
	PlaidItemID        uuid.UUID  `json:"plaid_item_id"`
	PlaidTransactionID string     `json:"plaid_transaction_id"`
	JournalEntryID     *uuid.UUID `json:"journal_entry_id,omitempty"`
	AmountCents        int64      `json:"amount_cents"`
	Description        string     `json:"description"`
	Category           string     `json:"category"`
	PostedAt           time.Time  `json:"posted_at"`
	CreatedAt          time.Time  `json:"created_at"`
}
