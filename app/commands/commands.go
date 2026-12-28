package commands

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/schedule"
)

var All = []laravel.Command{
	Setup{},
	Recover{},
	Demo{},
}

func Schedule(_ context.Context, s *schedule.Schedule) {
	s.Command("banking:recover").EveryMinute()
}
