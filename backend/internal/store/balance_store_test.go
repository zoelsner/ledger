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

	require.Equal(t, int64(299500), balMap["Checking"])
	require.Equal(t, int64(-300000), balMap["Salary"])
	require.Equal(t, int64(500), balMap["Coffee"])
}

func TestBalanceStore_GetByAccountID(t *testing.T) {
	database := testDB(t)
	as := store.NewAccountStore(database)
	es := store.NewEntryStore(database)
	bs := store.NewBalanceStore(database)
	ctx := context.Background()

	checking, _ := as.Create(ctx, "Checking", domain.AccountTypeAsset)
	salary, _ := as.Create(ctx, "Salary", domain.AccountTypeIncome)

	_, err := es.Create(ctx, store.CreateEntryInput{
		Description: "salary",
		LineItems: []store.CreateLineItemInput{
			{AccountID: checking.ID, AmountCents: 300000},
			{AccountID: salary.ID, AmountCents: -300000},
		},
	})
	require.NoError(t, err)

	bal, err := bs.GetByAccountID(ctx, checking.ID)
	require.NoError(t, err)
	require.Equal(t, int64(300000), bal.BalanceCents)
	require.Equal(t, "Checking", bal.AccountName)
}
