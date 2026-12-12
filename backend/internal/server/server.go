// Package server wires services, handlers and middleware into one http.Handler.
package server

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"mobizilla/backend/internal/auth"
	"mobizilla/backend/internal/cart"
	"mobizilla/backend/internal/catalog"
	"mobizilla/backend/internal/chat"
	"mobizilla/backend/internal/config"
	"mobizilla/backend/internal/httpx"
	"mobizilla/backend/internal/orders"
	"mobizilla/backend/internal/repairs"
	"mobizilla/backend/internal/tradein"
)

// Deps are the shared dependencies.
type Deps struct {
	Config *config.Config
	Pool   *pgxpool.Pool
	Log    *slog.Logger
	Limits *httpx.Limits
}

// New builds the root handler and returns the session store (for its janitor).
func New(d Deps) (http.Handler, *auth.Store) {
	cfg := d.Config
	store := auth.NewStore(d.Pool, cfg.CSRFSecret, cfg.Production(), cfg.AllowedOrigins)

	catSvc := catalog.NewService(d.Pool)
	repSvc := repairs.NewService(d.Pool)
	tiSvc := tradein.NewService(d.Pool)
	ordSvc := orders.NewService(d.Pool)
	kb := &chat.KB{Catalog: catSvc, Repairs: repSvc, TradeIn: tiSvc, Orders: ordSvc}

	mux := http.NewServeMux()
	auth.NewHandlers(store, d.Limits, d.Log).Register(mux)
	catalog.NewHandlers(catSvc).Register(mux)
	repairs.NewHandlers(repSvc, d.Limits, d.Log).Register(mux)
	tradein.NewHandlers(tiSvc, d.Limits, d.Log).Register(mux)
	cart.NewHandlers(cart.NewService(d.Pool, catSvc)).Register(mux)
	orders.NewHandlers(ordSvc, d.Limits, d.Log).Register(mux)
	chat.NewHandlers(kb, chat.NewClaude(cfg.AnthropicAPIKey, cfg.ChatModel, kb), d.Limits, d.Log).Register(mux)
	mux.Handle("GET /healthz", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}))
	// Everything else (unknown paths, wrong methods) is a JSON 404.
	mux.Handle("/", httpx.NotFoundHandler())

	h := httpx.Chain(mux,
		httpx.RequestID(),
		httpx.ClientIP(httpx.NewIPResolver(cfg.TrustedProxies).WithProxySecret(cfg.ProxySecret)),
		httpx.Logger(d.Log),
		httpx.Recover(d.Log),
		httpx.SecurityHeaders(cfg.Production()),
		httpx.GlobalRateLimit(d.Limits.Global),
		store.Load(),
		store.CSRF(),
	)
	return h, store
}
