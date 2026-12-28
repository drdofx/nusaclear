package tests

import (
	"crypto/rand"
	"encoding/base64"
	"os"
	"testing"

	"banking-architecture/bootstrap"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
)

const TestToken = "banking-local-test-token"

func testAppKey(t testing.TB) string {
	t.Helper()
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	return "base64:" + base64.StdEncoding.EncodeToString(buf)
}

func New(t testing.TB, role string, envVars map[string]string, options ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "sqlite::memory:"
	}
	vars := map[string]string{
		"APP_ENV":      "testing",
		"APP_KEY":      testAppKey(t),
		"BANKING_ROLE": role,
		"DATABASE_URL": dbURL,
		"RAIL_TOKEN":   TestToken,
	}
	for k, v := range envVars {
		vars[k] = v
	}
	env := config.NewEnv(vars)
	opts := append([]laraveltest.Option{
		laraveltest.Env(vars),
		laraveltest.RefreshDatabase,
		laraveltest.SeedOnce(),
	}, options...)
	return laraveltest.New(t, bootstrap.OptionsFor(env, role), opts...)
}
