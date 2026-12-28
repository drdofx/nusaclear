package commands

import (
	"context"
	"errors"
	"fmt"

	"banking-architecture/banking"
	"banking-architecture/jobs"
	"banking-architecture/models"
	"banking-architecture/services"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/queue"
)

const recoveryBatchSize = 100

type Recover struct{}

func (Recover) Name() string { return "banking:recover" }
func (Recover) Description() string {
	return "Requeue stale pending transfers or undelivered settlements"
}

func (Recover) Run(ctx context.Context, c *console.Console) error {
	svc := services.From(ctx)
	switch svc.Role {
	case "ada":
		return recoverAda(ctx, c)
	case "rail":
		return recoverRail(ctx, c)
	default:
		fmt.Fprintln(c.Stdout(), "Nothing to recover for role", svc.Role)
		return nil
	}
}

func recoverAda(ctx context.Context, c *console.Console) error {
	now := date.Now(ctx).UTC()
	due := db.Table("transfers").WhereEq("status", models.StatusPending).Where("recover_after", "<=", now)
	ids, err := due.OrderBy("recover_after").OrderBy("id").Limit(recoveryBatchSize).Pluck[string](ctx, "id")
	if err != nil {
		return err
	}
	queued := 0
	var failures []error
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return err
		}
		claimed, err := due.WhereEq("id", id).Update(ctx, db.Values{"recover_after": now.Add(banking.RecoverCooldown)})
		if err != nil {
			failures = append(failures, fmt.Errorf("claim transfer %s: %w", id, err))
			continue
		}
		if claimed == 0 {
			continue
		}
		if _, err := queue.Dispatch(ctx, jobs.SettleTransfer{ID: id}); err != nil {
			failures = append(failures, fmt.Errorf("enqueue transfer %s: %w", id, err))
			continue
		}
		queued++
	}
	fmt.Fprintf(c.Stdout(), "Queued %d pending transfer(s) for recovery.\n", queued)
	return errors.Join(failures...)
}

func recoverRail(ctx context.Context, c *console.Console) error {
	now := date.Now(ctx).UTC()
	due := db.Table("settlements").
		WhereRaw("NOT EXISTS (SELECT 1 FROM deliveries WHERE deliveries.reference = settlements.reference)").
		Where("recover_after", "<=", now)
	ids, err := due.OrderBy("recover_after").OrderBy("transfer_id").Limit(recoveryBatchSize).Pluck[string](ctx, "transfer_id")
	if err != nil {
		return err
	}
	queued := 0
	var failures []error
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return err
		}
		claimed, err := due.WhereEq("transfer_id", id).Update(ctx, db.Values{"recover_after": now.Add(banking.RecoverCooldown)})
		if err != nil {
			failures = append(failures, fmt.Errorf("claim settlement %s: %w", id, err))
			continue
		}
		if claimed == 0 {
			continue
		}
		if _, err := queue.Dispatch(ctx, jobs.DeliverCredit{ID: id}); err != nil {
			failures = append(failures, fmt.Errorf("enqueue credit delivery %s: %w", id, err))
			continue
		}
		queued++
	}
	fmt.Fprintf(c.Stdout(), "Queued %d undelivered settlement(s) for retry.\n", queued)
	return errors.Join(failures...)
}
