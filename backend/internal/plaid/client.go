package plaid

import (
	"context"
	"fmt"
	"math"
	"time"

	plaidSDK "github.com/plaid/plaid-go/v29/plaid"
)

type SyncedTransaction struct {
	TransactionID string
	AmountCents   int64
	Description   string
	Category      string
	PostedAt      time.Time
}

type Client struct {
	api *plaidSDK.APIClient
}

func NewClient(clientID, secret, env string) *Client {
	cfg := plaidSDK.NewConfiguration()
	cfg.AddDefaultHeader("PLAID-CLIENT-ID", clientID)
	cfg.AddDefaultHeader("PLAID-SECRET", secret)

	switch env {
	case "production":
		cfg.UseEnvironment(plaidSDK.Production)
	default:
		cfg.UseEnvironment(plaidSDK.Sandbox)
	}

	return &Client{api: plaidSDK.NewAPIClient(cfg)}
}

func (c *Client) CreateLinkToken(ctx context.Context) (string, error) {
	user := plaidSDK.NewLinkTokenCreateRequestUser("personal-finance-user")
	req := plaidSDK.NewLinkTokenCreateRequest(
		"Personal Ledger",
		"en",
		[]plaidSDK.CountryCode{plaidSDK.COUNTRYCODE_US},
		*user,
	)
	req.SetProducts([]plaidSDK.Products{plaidSDK.PRODUCTS_TRANSACTIONS})

	resp, _, err := c.api.PlaidApi.LinkTokenCreate(ctx).
		LinkTokenCreateRequest(*req).
		Execute()
	if err != nil {
		return "", fmt.Errorf("plaid link token: %w", err)
	}
	return resp.LinkToken, nil
}

func (c *Client) ExchangePublicToken(ctx context.Context, publicToken string) (accessToken, itemID string, err error) {
	req := plaidSDK.NewItemPublicTokenExchangeRequest(publicToken)

	resp, _, err := c.api.PlaidApi.ItemPublicTokenExchange(ctx).
		ItemPublicTokenExchangeRequest(*req).
		Execute()
	if err != nil {
		return "", "", fmt.Errorf("plaid exchange: %w", err)
	}
	return resp.AccessToken, resp.ItemId, nil
}

func (c *Client) SyncTransactions(ctx context.Context, accessToken, cursor string) ([]SyncedTransaction, string, error) {
	req := plaidSDK.NewTransactionsSyncRequest(accessToken)
	if cursor != "" {
		req.SetCursor(cursor)
	}

	var all []SyncedTransaction
	for {
		resp, _, err := c.api.PlaidApi.TransactionsSync(ctx).
			TransactionsSyncRequest(*req).
			Execute()
		if err != nil {
			return nil, "", fmt.Errorf("plaid sync: %w", err)
		}

		for _, txn := range resp.Added {
			if txn.Pending {
				continue
			}

			category := ""
			if txn.HasPersonalFinanceCategory() {
				cat := txn.GetPersonalFinanceCategory()
				category = cat.Primary
			}

			postedAt, _ := time.Parse("2006-01-02", txn.Date)

			all = append(all, SyncedTransaction{
				TransactionID: txn.TransactionId,
				AmountCents:   int64(math.Round(txn.Amount * 100)),
				Description:   txn.Name,
				Category:      category,
				PostedAt:      postedAt,
			})
		}

		if !resp.HasMore {
			return all, resp.NextCursor, nil
		}
		req.SetCursor(resp.NextCursor)
	}
}
