package transfers

import (
	"context"
	"errors"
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

type transferInput struct {
	TransferID  string `json:"transfer_id"`
	AmountRP    int64  `json:"amount_rp"`
	Sender      string `json:"sender,omitempty"`
	Beneficiary string `json:"beneficiary,omitempty"`
}

func (input *transferInput) Rules() validation.Rules {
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
	input, err := r.Validate[transferInput]()
	if err != nil {
		return web.Fail(err)
	}
	if input.TransferID != r.Header.Get("Idempotency-Key") {
		return web.Abortf(http.StatusBadRequest, "transfer_id must match Idempotency-Key")
	}
	instruction := models.Instruction{
		ID:          input.TransferID,
		Amount:      input.AmountRP,
		Sender:      input.Sender,
		Beneficiary: input.Beneficiary,
	}
	banking.ApplyDefaults(&instruction)

	transfer, created, err := services.From(r).Ada.Reserve(r, instruction)
	switch {
	case errors.Is(err, banking.ErrInvalidInput):
		return web.Abortf(http.StatusUnprocessableEntity, "%v", err)
	case errors.Is(err, banking.ErrConflict), errors.Is(err, banking.ErrRejected):
		return web.Abortf(http.StatusConflict, "%v", err)
	case err != nil:
		return web.Fail(err)
	}
	if created || transfer.Status == models.StatusPending {
		if _, err := queue.Dispatch(r, jobs.SettleTransfer{ID: transfer.ID}); err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(instruction).WithStatus(http.StatusAccepted).WithHeader("Location", "/transfers/"+transfer.ID)
}

func Show(r *web.Request) *web.Response {
	result, err := services.From(r).Ada.Transfer(r, r.PathValue("id"))
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(result)
}

func Trace(r *web.Request) *web.Response {
	result, err := services.From(r).Ada.Trace(r, r.PathValue("id"))
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(result).WithHeader("Cache-Control", "no-store")
}
