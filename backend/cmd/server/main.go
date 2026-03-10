package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/zachlefevre/ledger/backend/internal/db"
	"github.com/zachlefevre/ledger/backend/internal/handler"
	plaidClient "github.com/zachlefevre/ledger/backend/internal/plaid"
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
	plaidStore := store.NewPlaidStore(database)

	ah := handler.NewAccountHandler(accountStore)
	eh := handler.NewEntryHandler(entryStore)
	bh := handler.NewBalanceHandler(balanceStore)

	pc := plaidClient.NewClient(
		os.Getenv("PLAID_CLIENT_ID"),
		os.Getenv("PLAID_SECRET"),
		os.Getenv("PLAID_ENV"),
	)
	ph := handler.NewPlaidHandler(pc, plaidStore, entryStore)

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

		r.Post("/plaid/link-token", ph.CreateLinkToken)
		r.Post("/plaid/exchange", ph.Exchange)
		r.Get("/plaid/items", ph.ListItems)
		r.Post("/plaid/items/{id}/sync", ph.Sync)
		r.Get("/plaid/items/{id}/transactions", ph.ListTransactions)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
