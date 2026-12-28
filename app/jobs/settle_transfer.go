package jobs

import (
	"context"
	"time"

	"banking-architecture/services"
	"go.laravel.com/queue"
)

type SettleTransfer struct {
	ID string `json:"id"`
}

func (j SettleTransfer) Handle(ctx context.Context) error {
	return services.From(ctx).Ada.ProcessPending(ctx, j.ID)
}

func (SettleTransfer) JobName() string {
	return "banking.settleTransfer"
}

func (SettleTransfer) JobOptions() queue.Options {
	return queue.Options{
		Tries: 8,
		Backoff: []time.Duration{
			250 * time.Millisecond,
			500 * time.Millisecond,
			1 * time.Second,
			2 * time.Second,
			5 * time.Second,
		},
		Timeout: 10 * time.Second,
	}
}
