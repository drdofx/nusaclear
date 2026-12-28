package services

import (
	"context"
	"log/slog"
	"sync/atomic"

	"banking-architecture/banking"
	"banking-architecture/metrics"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
)

// Services is the thin dependency container attached to the Laravel app.
// Database connections stay on context and are accessed via db.Table / db.Transaction.
type Services struct {
	AppEnv        string
	Role          string
	Token         string
	OperatorToken string
	MaxAmount     int64
	Metrics       *metrics.Registry
	Peers         *banking.PeerClient
	Ada           *banking.AdaEngine
	Rail          *banking.RailEngine
	Bima          *banking.BimaEngine

	dropResponse bool
	dropped      *atomic.Bool
}

func New(env *config.Env, _ *laravel.App) Services {
	appEnv := env.String("APP_ENV", "local")
	role := env.String("BANKING_ROLE", "ada")
	token := env.String("RAIL_TOKEN", "")
	operatorToken := env.String("OPERATOR_TOKEN", "")
	railURL := env.String("RAIL_URL", "")
	bimaURL := env.String("BIMA_URL", "")
	maxAmount := int64(env.Int("MAX_TRANSFER_AMOUNT_RP", int(banking.DefaultMaxTransferAmount)))
	if maxAmount <= 0 {
		maxAmount = banking.DefaultMaxTransferAmount
	}
	peers := banking.NewPeerClient(httpclient.New(httpclient.Options{Logger: slog.Default()}), railURL, bimaURL, token)
	return Services{
		AppEnv:        appEnv,
		Role:          role,
		Token:         token,
		OperatorToken: operatorToken,
		MaxAmount:     maxAmount,
		Metrics:       metrics.New(role),
		Peers:         peers,
		Ada:           banking.NewAdaEngine(peers, maxAmount),
		Rail:          banking.NewRailEngine(peers, maxAmount),
		Bima:          banking.NewBimaEngine(peers, maxAmount),
		dropResponse:  env.Bool("DROP_RAIL_RESPONSE", false),
		dropped:       new(atomic.Bool),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func (s *Services) DropResponse() bool {
	return s.dropResponse && s.dropped.CompareAndSwap(false, true)
}
