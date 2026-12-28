package commands

import (
	"context"
	"errors"

	"banking-architecture/banking"
	"go.laravel.com"
	"go.laravel.com/console"
)

type Demo struct{}

func (Demo) Name() string { return "banking:demo" }
func (Demo) Description() string {
	return "Verify transfer invariants with disposable SQLite databases"
}
func (Demo) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "scenario", Description: "normal or lost-response", Required: true}}
}
func (Demo) Run(ctx context.Context, c *console.Console) error {
	scenario := c.Args[0]
	if scenario != "normal" && scenario != "lost-response" {
		return errors.New("scenario must be normal or lost-response")
	}
	return banking.Demo(ctx, scenario == "lost-response")
}
