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
