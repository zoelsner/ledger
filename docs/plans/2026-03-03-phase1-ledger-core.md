# Phase 1: Ledger Core Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a working double-entry accounting REST API in Go with PostgreSQL — create accounts, post balanced journal entries, and query balances.

**Architecture:** Standard Go project layout with `cmd/server` entrypoint, `internal/` packages for domain logic, handlers, and database. Chi router for HTTP. `database/sql` + `lib/pq` for Postgres (no ORM). SQL migrations managed via migration files applied at startup.

**Tech Stack:** Go 1.22+, PostgreSQL 17, Chi router, lib/pq, Google UUID, testify (tests)

---

### Task 0: Install Dependencies

**Step 1: Install Go and PostgreSQL via Homebrew**

```bash
brew install go postgresql@17
```

**Step 2: Start PostgreSQL and create the database**

```bash
brew services start postgresql@17
createdb ledger_dev
```

**Step 3: Verify installations**

Run: `go version`
Expected: `go version go1.2x.x darwin/arm64`

Run: `psql ledger_dev -c "SELECT 1;"`
Expected: Returns `1`

---

### Task 1: Scaffold Go Project

**Files:**
- Create: `backend/cmd/server/main.go`
- Create: `backend/go.mod`

**Step 1: Initialize Go module**

```bash
cd backend && go mod init github.com/zachlefevre/ledger/backend
```

**Step 2: Write minimal main.go**

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok"}`)
	})

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

**Step 3: Run the server and test health endpoint**

Run: `cd backend && go run ./cmd/server`
In another terminal: `curl http://localhost:8080/healthz`
Expected: `{"status":"ok"}`

**Step 4: Commit**

```bash
git add backend/
git commit -m "feat: scaffold Go project with health endpoint"
```

---

### Task 2: Database Connection & Migrations

**Files:**
- Create: `backend/internal/db/db.go`
- Create: `backend/internal/db/migrations/001_create_accounts.sql`
- Create: `backend/internal/db/migrations/002_create_journal_entries.sql`
- Create: `backend/internal/db/migrations/003_create_line_items.sql`
- Modify: `backend/cmd/server/main.go`

**Step 1: Install Go dependencies**

```bash
cd backend && go get github.com/lib/pq github.com/google/uuid github.com/go-chi/chi/v5
```

**Step 2: Write migration SQL files**

`001_create_accounts.sql`:
```sql
CREATE TABLE IF NOT EXISTS accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    type TEXT NOT NULL CHECK (type IN ('asset', 'liability', 'equity', 'income', 'expense')),
    currency TEXT NOT NULL DEFAULT 'USD',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

`002_create_journal_entries.sql`:
```sql
CREATE TABLE IF NOT EXISTS journal_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    description TEXT NOT NULL,
    posted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

`003_create_line_items.sql`:
```sql
CREATE TABLE IF NOT EXISTS line_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    journal_entry_id UUID NOT NULL REFERENCES journal_entries(id),
    account_id UUID NOT NULL REFERENCES accounts(id),
    amount_cents BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_line_items_journal_entry ON line_items(journal_entry_id);
CREATE INDEX IF NOT EXISTS idx_line_items_account ON line_items(account_id);
```

**Step 3: Write db.go — connection + migration runner**

```go
package db

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/lib/pq"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func Connect(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return db, nil
}

func Migrate(db *sql.DB) error {
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		content, err := migrationsFS.ReadFile(filepath.Join("migrations", name))
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		if _, err := db.Exec(string(content)); err != nil {
			return fmt.Errorf("exec %s: %w", name, err)
		}
		log.Printf("migration applied: %s", name)
	}
	return nil
}
```

**Step 4: Update main.go to connect and migrate**

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/zachlefevre/ledger/backend/internal/db"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://localhost:5432/ledger_dev?sslmode=disable"
	}

	database, err := db.Connect(dbURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		log.Fatalf("db migrate: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok"}`)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
```

**Step 5: Run to verify migrations apply**

Run: `cd backend && go run ./cmd/server`
Expected: Logs show `migration applied: 001_...`, `002_...`, `003_...`

Run: `psql ledger_dev -c "\dt"`
Expected: Tables `accounts`, `journal_entries`, `line_items` listed

**Step 6: Commit**

```bash
git add backend/
git commit -m "feat: add database connection, migrations, and schema"
```

---

### Task 3: Account Domain Model & Store

**Files:**
- Create: `backend/internal/domain/account.go`
- Create: `backend/internal/store/account_store.go`
- Create: `backend/internal/store/account_store_test.go`

**Step 1: Write the domain model**

```go
package domain

import (
	"time"

	"github.com/google/uuid"
)

type AccountType string

const (
	AccountTypeAsset     AccountType = "asset"
	AccountTypeLiability AccountType = "liability"
	AccountTypeEquity    AccountType = "equity"
	AccountTypeIncome    AccountType = "income"
	AccountTypeExpense   AccountType = "expense"
)

func ValidAccountType(t string) bool {
	switch AccountType(t) {
	case AccountTypeAsset, AccountTypeLiability, AccountTypeEquity, AccountTypeIncome, AccountTypeExpense:
		return true
	}
	return false
}

type Account struct {
	ID        uuid.UUID   `json:"id"`
	Name      string      `json:"name"`
	Type      AccountType `json:"type"`
	Currency  string      `json:"currency"`
	CreatedAt time.Time   `json:"created_at"`
}
```

**Step 2: Write the account store**

```go
package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/zachlefevre/ledger/backend/internal/domain"
)

type AccountStore struct {
	db *sql.DB
}

func NewAccountStore(db *sql.DB) *AccountStore {
	return &AccountStore{db: db}
}

func (s *AccountStore) Create(ctx context.Context, name string, acctType domain.AccountType) (*domain.Account, error) {
	a := &domain.Account{}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO accounts (name, type) VALUES ($1, $2)
		 RETURNING id, name, type, currency, created_at`,
		name, string(acctType),
	).Scan(&a.ID, &a.Name, &a.Type, &a.Currency, &a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create account: %w", err)
	}
	return a, nil
}

func (s *AccountStore) List(ctx context.Context) ([]domain.Account, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, type, currency, created_at FROM accounts ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	defer rows.Close()

	var accounts []domain.Account
	for rows.Next() {
		var a domain.Account
		if err := rows.Scan(&a.ID, &a.Name, &a.Type, &a.Currency, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan account: %w", err)
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func (s *AccountStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	a := &domain.Account{}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, type, currency, created_at FROM accounts WHERE id = $1`, id,
	).Scan(&a.ID, &a.Name, &a.Type, &a.Currency, &a.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get account: %w", err)
	}
	return a, nil
}
```

**Step 3: Write the failing test**

```go
package store_test

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/zachlefevre/ledger/backend/internal/db"
	"github.com/zachlefevre/ledger/backend/internal/domain"
	"github.com/zachlefevre/ledger/backend/internal/store"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://localhost:5432/ledger_test?sslmode=disable"
	}
	database, err := db.Connect(url)
	require.NoError(t, err)
	require.NoError(t, db.Migrate(database))
	t.Cleanup(func() {
		database.Exec("DELETE FROM line_items")
		database.Exec("DELETE FROM journal_entries")
		database.Exec("DELETE FROM accounts")
		database.Close()
	})
	return database
}

func TestAccountStore_CreateAndGet(t *testing.T) {
	database := testDB(t)
	s := store.NewAccountStore(database)
	ctx := context.Background()

	created, err := s.Create(ctx, "Checking Account", domain.AccountTypeAsset)
	require.NoError(t, err)
	require.Equal(t, "Checking Account", created.Name)
	require.Equal(t, domain.AccountTypeAsset, created.Type)
	require.NotEmpty(t, created.ID)

	fetched, err := s.GetByID(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, created.ID, fetched.ID)
	require.Equal(t, "Checking Account", fetched.Name)
}

func TestAccountStore_List(t *testing.T) {
	database := testDB(t)
	s := store.NewAccountStore(database)
	ctx := context.Background()

	_, err := s.Create(ctx, "Checking", domain.AccountTypeAsset)
	require.NoError(t, err)
	_, err = s.Create(ctx, "Credit Card", domain.AccountTypeLiability)
	require.NoError(t, err)

	accounts, err := s.List(ctx)
	require.NoError(t, err)
	require.Len(t, accounts, 2)
}
```

**Step 4: Create test database and run tests**

```bash
createdb ledger_test
cd backend && go get github.com/stretchr/testify
go test ./internal/store/ -v -count=1
```

Expected: All tests PASS

**Step 5: Commit**

```bash
git add backend/
git commit -m "feat: add account domain model and store with tests"
```

---

### Task 4: Journal Entry Domain Model & Store

**Files:**
- Create: `backend/internal/domain/entry.go`
- Create: `backend/internal/store/entry_store.go`
- Create: `backend/internal/store/entry_store_test.go`

**Step 1: Write the domain models**

```go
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
```

**Step 2: Write the entry store with balance-check enforcement**

```go
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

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

// unused import guard
var _ = time.Now
```

Wait — remove the unused `time` import guard. The `time` package isn't needed in this file. Let me fix that in the actual plan code: remove the `time` import from `entry_store.go` since `domain.JournalEntry` already has the `time.Time` fields parsed by the scanner.

**Step 3: Write the failing tests**

```go
package store_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/zachlefevre/ledger/backend/internal/domain"
	"github.com/zachlefevre/ledger/backend/internal/store"
)

func TestEntryStore_CreateBalanced(t *testing.T) {
	database := testDB(t)
	as := store.NewAccountStore(database)
	es := store.NewEntryStore(database)
	ctx := context.Background()

	checking, err := as.Create(ctx, "Checking", domain.AccountTypeAsset)
	require.NoError(t, err)
	salary, err := as.Create(ctx, "Salary", domain.AccountTypeIncome)
	require.NoError(t, err)

	entry, err := es.Create(ctx, store.CreateEntryInput{
		Description: "March salary",
		LineItems: []store.CreateLineItemInput{
			{AccountID: checking.ID, AmountCents: 300000},
			{AccountID: salary.ID, AmountCents: -300000},
		},
	})
	require.NoError(t, err)
	require.Equal(t, "March salary", entry.Description)
	require.Len(t, entry.LineItems, 2)
}

func TestEntryStore_RejectUnbalanced(t *testing.T) {
	database := testDB(t)
	as := store.NewAccountStore(database)
	es := store.NewEntryStore(database)
	ctx := context.Background()

	checking, _ := as.Create(ctx, "Checking", domain.AccountTypeAsset)

	_, err := es.Create(ctx, store.CreateEntryInput{
		Description: "bad entry",
		LineItems: []store.CreateLineItemInput{
			{AccountID: checking.ID, AmountCents: 500},
		},
	})
	require.Error(t, err)
}

func TestEntryStore_GetByID(t *testing.T) {
	database := testDB(t)
	as := store.NewAccountStore(database)
	es := store.NewEntryStore(database)
	ctx := context.Background()

	a1, _ := as.Create(ctx, "Cash", domain.AccountTypeAsset)
	a2, _ := as.Create(ctx, "Revenue", domain.AccountTypeIncome)

	created, err := es.Create(ctx, store.CreateEntryInput{
		Description: "payment received",
		LineItems: []store.CreateLineItemInput{
			{AccountID: a1.ID, AmountCents: 1000},
			{AccountID: a2.ID, AmountCents: -1000},
		},
	})
	require.NoError(t, err)

	fetched, err := es.GetByID(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, created.ID, fetched.ID)
	require.Len(t, fetched.LineItems, 2)

	// Non-existent entry returns nil
	notFound, err := es.GetByID(ctx, uuid.New())
	require.NoError(t, err)
	require.Nil(t, notFound)
}
```

**Step 4: Run tests**

```bash
cd backend && go test ./internal/store/ -v -count=1
```

Expected: All tests PASS

**Step 5: Commit**

```bash
git add backend/
git commit -m "feat: add journal entry store with balance enforcement"
```

---

### Task 5: Balance Query Store

**Files:**
- Create: `backend/internal/store/balance_store.go`
- Add tests to: `backend/internal/store/entry_store_test.go`

**Step 1: Write the balance store**

```go
package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

type Balance struct {
	AccountID   uuid.UUID `json:"account_id"`
	AccountName string    `json:"account_name"`
	AccountType string    `json:"account_type"`
	BalanceCents int64    `json:"balance_cents"`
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
```

**Step 2: Write balance tests**

Add to a new file `backend/internal/store/balance_store_test.go`:

```go
package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zachlefevre/ledger/backend/internal/domain"
	"github.com/zachlefevre/ledger/backend/internal/store"
)

func TestBalanceStore_GetAll(t *testing.T) {
	database := testDB(t)
	as := store.NewAccountStore(database)
	es := store.NewEntryStore(database)
	bs := store.NewBalanceStore(database)
	ctx := context.Background()

	checking, _ := as.Create(ctx, "Checking", domain.AccountTypeAsset)
	salary, _ := as.Create(ctx, "Salary", domain.AccountTypeIncome)
	coffee, _ := as.Create(ctx, "Coffee", domain.AccountTypeExpense)

	// Receive salary: +3000 checking, -3000 salary income
	_, err := es.Create(ctx, store.CreateEntryInput{
		Description: "salary",
		LineItems: []store.CreateLineItemInput{
			{AccountID: checking.ID, AmountCents: 300000},
			{AccountID: salary.ID, AmountCents: -300000},
		},
	})
	require.NoError(t, err)

	// Buy coffee: +500 expense, -500 checking
	_, err = es.Create(ctx, store.CreateEntryInput{
		Description: "coffee",
		LineItems: []store.CreateLineItemInput{
			{AccountID: coffee.ID, AmountCents: 500},
			{AccountID: checking.ID, AmountCents: -500},
		},
	})
	require.NoError(t, err)

	balances, err := bs.GetAll(ctx)
	require.NoError(t, err)
	require.Len(t, balances, 3)

	balMap := map[string]int64{}
	for _, b := range balances {
		balMap[b.AccountName] = b.BalanceCents
	}

	require.Equal(t, int64(299500), balMap["Checking"])  // 3000 - 5 = 2995 dollars = 299500 cents
	require.Equal(t, int64(-300000), balMap["Salary"])    // income is negative (credit normal)
	require.Equal(t, int64(500), balMap["Coffee"])         // expense is positive (debit normal)
}
```

**Step 3: Run tests**

```bash
cd backend && go test ./internal/store/ -v -count=1
```

Expected: All tests PASS

**Step 4: Commit**

```bash
git add backend/
git commit -m "feat: add balance store with aggregation query"
```

---

### Task 6: HTTP Handlers & Router

**Files:**
- Create: `backend/internal/handler/accounts.go`
- Create: `backend/internal/handler/entries.go`
- Create: `backend/internal/handler/balances.go`
- Create: `backend/internal/handler/respond.go`
- Modify: `backend/cmd/server/main.go`

**Step 1: Write the response helper**

```go
package handler

import (
	"encoding/json"
	"net/http"
)

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"error": msg})
}
```

**Step 2: Write account handlers**

```go
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/zachlefevre/ledger/backend/internal/domain"
	"github.com/zachlefevre/ledger/backend/internal/store"
)

type AccountHandler struct {
	store *store.AccountStore
}

func NewAccountHandler(s *store.AccountStore) *AccountHandler {
	return &AccountHandler{store: s}
}

func (h *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}
	if !domain.ValidAccountType(req.Type) {
		respondError(w, http.StatusBadRequest, "type must be one of: asset, liability, equity, income, expense")
		return
	}

	acct, err := h.store.Create(r.Context(), req.Name, domain.AccountType(req.Type))
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, acct)
}

func (h *AccountHandler) List(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.store.List(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if accounts == nil {
		accounts = []domain.Account{}
	}
	respondJSON(w, http.StatusOK, accounts)
}

func (h *AccountHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid account ID")
		return
	}
	acct, err := h.store.GetByID(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if acct == nil {
		respondError(w, http.StatusNotFound, "account not found")
		return
	}
	respondJSON(w, http.StatusOK, acct)
}
```

**Step 3: Write entry handlers**

```go
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/zachlefevre/ledger/backend/internal/domain"
	"github.com/zachlefevre/ledger/backend/internal/store"
)

type EntryHandler struct {
	store *store.EntryStore
}

func NewEntryHandler(s *store.EntryStore) *EntryHandler {
	return &EntryHandler{store: s}
}

func (h *EntryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Description string `json:"description"`
		LineItems   []struct {
			AccountID   string `json:"account_id"`
			AmountCents int64  `json:"amount_cents"`
		} `json:"line_items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.Description == "" {
		respondError(w, http.StatusBadRequest, "description is required")
		return
	}
	if len(req.LineItems) < 2 {
		respondError(w, http.StatusBadRequest, "at least 2 line items required")
		return
	}

	items := make([]store.CreateLineItemInput, len(req.LineItems))
	for i, li := range req.LineItems {
		id, err := uuid.Parse(li.AccountID)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid account_id in line item")
			return
		}
		items[i] = store.CreateLineItemInput{
			AccountID:   id,
			AmountCents: li.AmountCents,
		}
	}

	entry, err := h.store.Create(r.Context(), store.CreateEntryInput{
		Description: req.Description,
		LineItems:   items,
	})
	if err != nil {
		if err == store.ErrUnbalanced {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, entry)
}

func (h *EntryHandler) List(w http.ResponseWriter, r *http.Request) {
	entries, err := h.store.List(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if entries == nil {
		entries = []domain.JournalEntry{}
	}
	respondJSON(w, http.StatusOK, entries)
}

func (h *EntryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid entry ID")
		return
	}
	entry, err := h.store.GetByID(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if entry == nil {
		respondError(w, http.StatusNotFound, "entry not found")
		return
	}
	respondJSON(w, http.StatusOK, entry)
}
```

**Step 4: Write balance handler**

```go
package handler

import (
	"net/http"

	"github.com/zachlefevre/ledger/backend/internal/store"
)

type BalanceHandler struct {
	store *store.BalanceStore
}

func NewBalanceHandler(s *store.BalanceStore) *BalanceHandler {
	return &BalanceHandler{store: s}
}

func (h *BalanceHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	balances, err := h.store.GetAll(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if balances == nil {
		balances = []store.Balance{}
	}
	respondJSON(w, http.StatusOK, balances)
}
```

**Step 5: Wire up main.go with Chi router**

```go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/zachlefevre/ledger/backend/internal/db"
	"github.com/zachlefevre/ledger/backend/internal/handler"
	"github.com/zachlefevre/ledger/backend/internal/store"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://localhost:5432/ledger_dev?sslmode=disable"
	}

	database, err := db.Connect(dbURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		log.Fatalf("db migrate: %v", err)
	}

	accountStore := store.NewAccountStore(database)
	entryStore := store.NewEntryStore(database)
	balanceStore := store.NewBalanceStore(database)

	ah := handler.NewAccountHandler(accountStore)
	eh := handler.NewEntryHandler(entryStore)
	bh := handler.NewBalanceHandler(balanceStore)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api", func(r chi.Router) {
		r.Post("/accounts", ah.Create)
		r.Get("/accounts", ah.List)
		r.Get("/accounts/{id}", ah.GetByID)

		r.Post("/entries", eh.Create)
		r.Get("/entries", eh.List)
		r.Get("/entries/{id}", eh.GetByID)

		r.Get("/balances", bh.GetAll)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
```

**Step 6: Build and verify**

```bash
cd backend && go build ./cmd/server
```

Expected: Compiles with no errors

**Step 7: Commit**

```bash
git add backend/
git commit -m "feat: add REST API handlers and Chi router"
```

---

### Task 7: End-to-End Smoke Test

**Step 1: Start the server**

```bash
cd backend && go run ./cmd/server &
```

**Step 2: Create accounts**

```bash
curl -s -X POST http://localhost:8080/api/accounts \
  -H "Content-Type: application/json" \
  -d '{"name":"Checking Account","type":"asset"}' | jq .

curl -s -X POST http://localhost:8080/api/accounts \
  -H "Content-Type: application/json" \
  -d '{"name":"Salary Income","type":"income"}' | jq .

curl -s -X POST http://localhost:8080/api/accounts \
  -H "Content-Type: application/json" \
  -d '{"name":"Coffee Expense","type":"expense"}' | jq .
```

**Step 3: Post a journal entry (salary)**

Use the account IDs from step 2:

```bash
curl -s -X POST http://localhost:8080/api/entries \
  -H "Content-Type: application/json" \
  -d '{
    "description": "March salary",
    "line_items": [
      {"account_id": "<CHECKING_ID>", "amount_cents": 300000},
      {"account_id": "<SALARY_ID>", "amount_cents": -300000}
    ]
  }' | jq .
```

**Step 4: Post another entry (coffee)**

```bash
curl -s -X POST http://localhost:8080/api/entries \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Morning coffee",
    "line_items": [
      {"account_id": "<COFFEE_ID>", "amount_cents": 500},
      {"account_id": "<CHECKING_ID>", "amount_cents": -500}
    ]
  }' | jq .
```

**Step 5: Verify an unbalanced entry is rejected**

```bash
curl -s -X POST http://localhost:8080/api/entries \
  -H "Content-Type: application/json" \
  -d '{
    "description": "bad entry",
    "line_items": [
      {"account_id": "<CHECKING_ID>", "amount_cents": 9999}
    ]
  }' | jq .
```

Expected: `{"error": "at least 2 line items required"}`

**Step 6: Check balances**

```bash
curl -s http://localhost:8080/api/balances | jq .
```

Expected: Checking = 299500, Salary = -300000, Coffee = 500

**Step 7: Verify all list/get endpoints**

```bash
curl -s http://localhost:8080/api/accounts | jq .
curl -s http://localhost:8080/api/entries | jq .
```

**Step 8: Commit (if any fixes were needed)**

```bash
git add backend/ && git commit -m "fix: address issues found in smoke test" || echo "nothing to commit"
```

---

## Summary

| Task | What | Key Files |
|------|------|-----------|
| 0 | Install Go + PostgreSQL | System deps |
| 1 | Scaffold Go project | `cmd/server/main.go`, `go.mod` |
| 2 | Database connection + migrations | `internal/db/`, migration SQL |
| 3 | Account model + store | `internal/domain/account.go`, `internal/store/account_store.go` |
| 4 | Journal entry model + store | `internal/domain/entry.go`, `internal/store/entry_store.go` |
| 5 | Balance query store | `internal/store/balance_store.go` |
| 6 | HTTP handlers + router | `internal/handler/`, `cmd/server/main.go` |
| 7 | End-to-end smoke test | Manual curl verification |

**Convention reminder:** All money is stored as `amount_cents` (int64). Positive = debit, negative = credit. Every journal entry must sum to zero.
