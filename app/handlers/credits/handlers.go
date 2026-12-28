package credits

import (
	"context"
	"errors"
	"net/http"

	"banking-architecture/banking"
	"banking-architecture/models"
	"banking-architecture/services"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type creditInput struct {
	TransferID          string `json:"transfer_id"`
	SettlementReference string `json:"settlement_reference"`
	AmountRP            int64  `json:"amount_rp"`
	Sender              string `json:"sender"`
	Beneficiary         string `json:"beneficiary"`
	RejectionReason     string `json:"rejection_reason,omitempty"`
}

func (input *creditInput) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.TransferID, rule.Bail, rule.Required, rule.Func(func(_ context.Context, field validation.Field) error {
			if !banking.ValidID(field.String()) {
				return field.Fail("transfer ID must be 1-64 alphanumeric, underscore, or hyphen characters")
			}
			return nil
		})),
		rule.Field(&input.SettlementReference, rule.Bail, rule.Required),
		rule.Field(&input.AmountRP, rule.Bail, rule.Required, rule.Min[int64](1), rule.Max[int64](banking.MaxTransferAmount)),
		rule.Field(&input.Sender, rule.Bail, rule.Required, rule.Func(func(_ context.Context, field validation.Field) error {
			if !banking.ValidSender(field.String()) {
				return field.Fail("sender must be rani or sari")
			}
			return nil
		})),
		rule.Field(&input.Beneficiary, rule.Bail, rule.Required, rule.Func(func(_ context.Context, field validation.Field) error {
			if !banking.ValidBeneficiary(field.String()) {
				return field.Fail("beneficiary must be dimas or tono")
			}
			return nil
		})),
	)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[creditInput]()
	if err != nil {
		return web.Fail(err)
	}
	receipt := models.Receipt{
		ID:          input.TransferID,
		Reference:   input.SettlementReference,
		Amount:      input.AmountRP,
		Sender:      input.Sender,
		Beneficiary: input.Beneficiary,
		Rejection:   input.RejectionReason,
	}
	if !banking.ValidSettlement(receipt) {
		return web.Abortf(http.StatusUnprocessableEntity, "invalid settlement receipt")
	}
	err = services.From(r).Bima.Credit(r, receipt)
	switch {
	case errors.Is(err, banking.ErrInvalidInput):
		return web.Abortf(http.StatusUnprocessableEntity, "%v", err)
	case errors.Is(err, banking.ErrConflict), errors.Is(err, banking.ErrRejected):
		return web.Abortf(http.StatusConflict, "%v", err)
	case err != nil:
		return web.Fail(err)
	}
	return web.NoContent()
}

func Show(r *web.Request) *web.Response {
	result, err := services.From(r).Bima.CreditStatus(r, r.PathValue("id"))
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(result)
}
