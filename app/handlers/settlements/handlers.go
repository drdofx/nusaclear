package settlements

import (
	"context"
	"errors"
	"io"
	"net/http"

	"banking-architecture/banking"
	"banking-architecture/jobs"
	"banking-architecture/models"
	"banking-architecture/services"
	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type settlementInput struct {
	TransferID  string `json:"transfer_id"`
	AmountRP    int64  `json:"amount_rp"`
	Sender      string `json:"sender,omitempty"`
	Beneficiary string `json:"beneficiary,omitempty"`
}

func (input *settlementInput) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.TransferID, rule.Bail, rule.Required, rule.Func(func(_ context.Context, field validation.Field) error {
			if !banking.ValidID(field.String()) {
				return field.Fail("transfer ID must be 1-64 alphanumeric, underscore, or hyphen characters")
			}
			return nil
		})),
		rule.Field(&input.AmountRP, rule.Bail, rule.Required, rule.Min[int64](1)),
		rule.Field(&input.Sender, rule.Func(func(_ context.Context, field validation.Field) error {
			if field.String() != "" && !banking.ValidID(field.String()) {
				return field.Fail("sender must be 1-64 alphanumeric, underscore, or hyphen characters")
			}
			return nil
		})),
		rule.Field(&input.Beneficiary, rule.Func(func(_ context.Context, field validation.Field) error {
			if field.String() != "" && !banking.ValidID(field.String()) {
				return field.Fail("beneficiary must be 1-64 alphanumeric, underscore, or hyphen characters")
			}
			return nil
		})),
	)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[settlementInput]()
	if err != nil {
		return web.Fail(err)
	}
	instruction := models.Instruction{
		ID:          input.TransferID,
		Amount:      input.AmountRP,
		Sender:      input.Sender,
		Beneficiary: input.Beneficiary,
	}
	banking.ApplyDefaults(&instruction)

	svc := services.From(r)
	result, created, err := svc.Rail.Settle(r, instruction)
	switch {
	case errors.Is(err, banking.ErrInvalidInput):
		return web.Abortf(http.StatusUnprocessableEntity, "%v", err)
	case errors.Is(err, banking.ErrConflict), errors.Is(err, banking.ErrRejected):
		return web.Abort(http.StatusConflict)
	case err != nil:
		return web.Fail(err)
	}
	if created && banking.ValidSettlement(result, svc.MaxAmount) {
		if _, err := queue.Dispatch(r, jobs.DeliverCredit{ID: result.ID}); err != nil {
			return web.Fail(err)
		}
	}
	if banking.ValidSettlement(result, svc.MaxAmount) && svc.DropResponse() {
		// Laravel aborts the connection when a streamed response returns an error.
		return web.Stream(func(io.Writer) error {
			return errors.New("simulated lost response after settlement commit")
		})
	}
	return web.JSON(result)
}

func Show(r *web.Request) *web.Response {
	result, err := services.From(r).Rail.Lookup(r, r.PathValue("id"))
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(result)
}

func Delivery(r *web.Request) *web.Response {
	attempts, err := services.From(r).Rail.DeliveryAttempts(r, r.PathValue("id"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]int{"attempts": attempts})
}
