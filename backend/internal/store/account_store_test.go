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
		database.Exec("DELETE FROM plaid_transactions")
		database.Exec("DELETE FROM plaid_items")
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
