package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/zachlefevre/ledger/backend/internal/domain"
	"github.com/zachlefevre/ledger/backend/internal/store"
)

func TestPlaidStore_CreateItem(t *testing.T) {
	database := testDB(t)
	s := store.NewPlaidStore(database)
	ctx := context.Background()

	item, err := s.CreateItem(ctx, "item-sandbox-123", "access-sandbox-abc", "Chase")
	require.NoError(t, err)
	require.NotEmpty(t, item.ID)
	require.Equal(t, "item-sandbox-123", item.ItemID)
	require.Equal(t, "Chase", item.InstitutionName)

	items, err := s.ListItems(ctx)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, item.ID, items[0].ID)
}

func TestPlaidStore_GetItemWithToken(t *testing.T) {
	database := testDB(t)
	s := store.NewPlaidStore(database)
	ctx := context.Background()

	item, err := s.CreateItem(ctx, "item-sandbox-456", "access-sandbox-def", "Wells Fargo")
	require.NoError(t, err)

	token, cursor, err := s.GetItemWithToken(ctx, item.ID)
	require.NoError(t, err)
	require.Equal(t, "access-sandbox-def", token)
	require.Equal(t, "", cursor)

	err = s.UpdateItemCursor(ctx, item.ID, "cursor-abc")
	require.NoError(t, err)

	_, cursor, err = s.GetItemWithToken(ctx, item.ID)
	require.NoError(t, err)
	require.Equal(t, "cursor-abc", cursor)
}

func TestPlaidStore_UpsertTransactions_Dedup(t *testing.T) {
	database := testDB(t)
	s := store.NewPlaidStore(database)
	ctx := context.Background()

	item, err := s.CreateItem(ctx, "item-dedup", "access-dedup", "Test Bank")
	require.NoError(t, err)

	now := time.Now().Truncate(time.Second)
	inputs := []store.CreatePlaidTransactionInput{
		{PlaidItemID: item.ID, TransactionID: "txn-1", AmountCents: 500, Description: "Coffee", Category: "FOOD_AND_DRINK", PostedAt: now},
		{PlaidItemID: item.ID, TransactionID: "txn-2", AmountCents: 2000, Description: "Gas", Category: "TRANSPORTATION", PostedAt: now},
	}

	saved, err := s.UpsertTransactions(ctx, inputs)
	require.NoError(t, err)
	require.Len(t, saved, 2)

	// Insert again — duplicates should be skipped
	saved2, err := s.UpsertTransactions(ctx, inputs)
	require.NoError(t, err)
	require.Len(t, saved2, 0)

	txns, err := s.ListTransactionsByItem(ctx, item.ID)
	require.NoError(t, err)
	require.Len(t, txns, 2)
}

func TestPlaidStore_GetOrCreateAccount(t *testing.T) {
	database := testDB(t)
	s := store.NewPlaidStore(database)
	ctx := context.Background()

	id1, err := s.GetOrCreateAccount(ctx, "Food & Dining", domain.AccountTypeExpense)
	require.NoError(t, err)
	require.NotEmpty(t, id1)

	// Same name should return same ID
	id2, err := s.GetOrCreateAccount(ctx, "Food & Dining", domain.AccountTypeExpense)
	require.NoError(t, err)
	require.Equal(t, id1, id2)

	// Different name should return different ID
	id3, err := s.GetOrCreateAccount(ctx, "Transportation", domain.AccountTypeExpense)
	require.NoError(t, err)
	require.NotEqual(t, id1, id3)
}
