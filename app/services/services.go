package services

import (
	"context"
	"log/slog"
	"sync/atomic"

	"banking-architecture/banking"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
)

// Services is the thin dependency container attached to the Laravel app.
// Database connections stay on context and are accessed via db.Table / db.Transaction.
type Services struct {
	Role  string
	Token string
	Peers *banking.PeerClient
	Ada   *banking.AdaEngine
	Rail  *banking.RailEngine
	Bima  *banking.BimaEngine

	dropResponse bool
	dropped      *atomic.Bool
}

func New(env *config.Env, _ *laravel.App) Services {
	role := env.String("BANKING_ROLE", "ada")
	token := env.String("RAIL_TOKEN", "")
	railURL := env.String("RAIL_URL", "")
	bimaURL := env.String("BIMA_URL", "")
	peers := banking.NewPeerClient(httpclient.New(httpclient.Options{Logger: slog.Default()}), railURL, bimaURL, token)
	return Services{
		Role:         role,
		Token:        token,
		Peers:        peers,
		Ada:          banking.NewAdaEngine(peers),
		Rail:         banking.NewRailEngine(peers),
		Bima:         banking.NewBimaEngine(),
		dropResponse: env.Bool("DROP_RAIL_RESPONSE", false),
		dropped:      new(atomic.Bool),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func (s *Services) DropResponse() bool {
	return s.dropResponse && s.dropped.CompareAndSwap(false, true)
}
