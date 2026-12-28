package feature_test

import (
	"testing"

	"banking-architecture/banking"
	"banking-architecture/tests"
)

func TestDemoScenarios(t *testing.T) {
	app := tests.New(t, "ada", nil)
	for _, tc := range []struct {
		name         string
		lostResponse bool
	}{
		{"normal", false},
		{"lost response after settlement", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := banking.Demo(app.Context(), tc.lostResponse); err != nil {
				t.Fatal(err)
			}
		})
	}
}
