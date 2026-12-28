package accounts

import (
	"context"
	"errors"
	"net/http"

	"banking-architecture/banking"
	"banking-architecture/services"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type createAccountInput struct {
	ID               string `json:"id"`
	OpeningBalanceRP int64  `json:"opening_balance_rp"`
}

func (input *createAccountInput) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.ID, rule.Bail, rule.Required, rule.Func(func(_ context.Context, field validation.Field) error {
			if !banking.ValidID(field.String()) {
				return field.Fail("account ID must be 1-64 alphanumeric, underscore, or hyphen characters")
			}
			return nil
		})),
		rule.Field(&input.OpeningBalanceRP, rule.Min[int64](0)),
	)
}

func Index(r *web.Request) *web.Response {
	svc := services.From(r)
	var (
		items any
		err   error
	)
	switch svc.Role {
	case "ada":
		items, err = svc.Ada.Accounts(r)
	case "bima":
		items, err = svc.Bima.Accounts(r)
	default:
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"accounts": items})
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[createAccountInput]()
	if err != nil {
		return web.Fail(err)
	}
	account, err := banking.CreateAccount(r, input.ID, input.OpeningBalanceRP)
	switch {
	case errors.Is(err, banking.ErrInvalidInput):
		return web.Abortf(http.StatusUnprocessableEntity, "%v", err)
	case errors.Is(err, banking.ErrConflict):
		return web.Abortf(http.StatusConflict, "%v", err)
	case err != nil:
		return web.Fail(err)
	}
	return web.JSON(account).WithStatus(http.StatusCreated)
}
