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
