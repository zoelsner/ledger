package domain

import (
	"time"

	"github.com/google/uuid"
)

type LineItem struct {
	ID             uuid.UUID `json:"id"`
	JournalEntryID uuid.UUID `json:"journal_entry_id"`
	AccountID      uuid.UUID `json:"account_id"`
	AmountCents    int64     `json:"amount_cents"`
	CreatedAt      time.Time `json:"created_at"`
}

type JournalEntry struct {
	ID          uuid.UUID  `json:"id"`
	Description string     `json:"description"`
	PostedAt    time.Time  `json:"posted_at"`
	CreatedAt   time.Time  `json:"created_at"`
	LineItems   []LineItem `json:"line_items"`
}
