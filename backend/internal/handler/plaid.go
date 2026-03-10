package handler

import (
	"encoding/json"
	"math"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/zachlefevre/ledger/backend/internal/domain"
	plaidClient "github.com/zachlefevre/ledger/backend/internal/plaid"
	"github.com/zachlefevre/ledger/backend/internal/store"
)

type PlaidHandler struct {
	client     *plaidClient.Client
	plaidStore *store.PlaidStore
	entryStore *store.EntryStore
}

func NewPlaidHandler(client *plaidClient.Client, ps *store.PlaidStore, es *store.EntryStore) *PlaidHandler {
	return &PlaidHandler{client: client, plaidStore: ps, entryStore: es}
}

func (h *PlaidHandler) CreateLinkToken(w http.ResponseWriter, r *http.Request) {
	token, err := h.client.CreateLinkToken(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"link_token": token})
}

func (h *PlaidHandler) Exchange(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PublicToken     string `json:"public_token"`
		InstitutionName string `json:"institution_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.PublicToken == "" {
		respondError(w, http.StatusBadRequest, "public_token is required")
		return
	}

	accessToken, itemID, err := h.client.ExchangePublicToken(r.Context(), req.PublicToken)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	item, err := h.plaidStore.CreateItem(r.Context(), itemID, accessToken, req.InstitutionName)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, item)
}

func (h *PlaidHandler) ListItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.plaidStore.ListItems(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []domain.PlaidItem{}
	}
	respondJSON(w, http.StatusOK, items)
}

func (h *PlaidHandler) Sync(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid item ID")
		return
	}

	accessToken, cursor, err := h.plaidStore.GetItemWithToken(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	txns, nextCursor, err := h.client.SyncTransactions(r.Context(), accessToken, cursor)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var inputs []store.CreatePlaidTransactionInput
	for _, t := range txns {
		inputs = append(inputs, store.CreatePlaidTransactionInput{
			PlaidItemID:   id,
			TransactionID: t.TransactionID,
			AmountCents:   t.AmountCents,
			Description:   t.Description,
			Category:      t.Category,
			PostedAt:      t.PostedAt,
		})
	}

	saved, err := h.plaidStore.UpsertTransactions(r.Context(), inputs)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Create journal entries for each new transaction
	for i, txn := range saved {
		mapping := plaidClient.Categorize(txn.Category, txn.AmountCents)

		debitAcctID, err := h.plaidStore.GetOrCreateAccount(r.Context(), mapping.DebitAccount, mapping.DebitType)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		creditAcctID, err := h.plaidStore.GetOrCreateAccount(r.Context(), mapping.CreditAccount, mapping.CreditType)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}

		amt := int64(math.Abs(float64(txn.AmountCents)))

		entry, err := h.entryStore.Create(r.Context(), store.CreateEntryInput{
			Description: txn.Description,
			LineItems: []store.CreateLineItemInput{
				{AccountID: debitAcctID, AmountCents: amt},
				{AccountID: creditAcctID, AmountCents: -amt},
			},
		})
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if err := h.plaidStore.LinkTransactionToEntry(r.Context(), txn.ID, entry.ID); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		saved[i].JournalEntryID = &entry.ID
	}

	if err := h.plaidStore.UpdateItemCursor(r.Context(), id, nextCursor); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"synced_count": len(saved),
		"transactions": saved,
	})
}

func (h *PlaidHandler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid item ID")
		return
	}

	txns, err := h.plaidStore.ListTransactionsByItem(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if txns == nil {
		txns = []domain.PlaidTransaction{}
	}
	respondJSON(w, http.StatusOK, txns)
}
