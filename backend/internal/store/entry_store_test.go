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
	salary, _ := as.Create(ctx, "Salary", domain.AccountTypeIncome)

	_, err := es.Create(ctx, store.CreateEntryInput{
		Description: "bad entry",
		LineItems: []store.CreateLineItemInput{
			{AccountID: checking.ID, AmountCents: 500},
			{AccountID: salary.ID, AmountCents: -100},
		},
	})
	require.ErrorIs(t, err, store.ErrUnbalanced)
}

func TestEntryStore_RejectTooFewLineItems(t *testing.T) {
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

	notFound, err := es.GetByID(ctx, uuid.New())
	require.NoError(t, err)
	require.Nil(t, notFound)
}
