package jobs

import (
	"context"
	"time"

	"banking-architecture/services"
	"go.laravel.com/queue"
)

type DeliverCredit struct {
	ID string `json:"id"`
}

func (j DeliverCredit) Handle(ctx context.Context) error {
	return services.From(ctx).Rail.DeliverCredit(ctx, j.ID)
}

func (DeliverCredit) JobName() string {
	return "banking.deliverCredit"
}

func (DeliverCredit) JobOptions() queue.Options {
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
