package config

import (
	"os"
	"strings"
	"testing"
)

func TestValidateJWTSecret(t *testing.T) {
	cases := map[string]struct {
		secret string
		want   string // part of the error; empty = accepted
	}{
		"missing":             {"", "required"},
		"unexpanded variable": {"${JWT_SECRET}", "placeholder"},
		"long unexpanded":     {"${JWT_SECRET}" + strings.Repeat("x", 40), "placeholder"},
		"old compose default": {"change-this-in-production", "placeholder"},
		"old env example":     {"your-super-secret-key-change-in-production", "placeholder"},
		"31 characters":       {strings.Repeat("a", 31), "too short"},
		"32 characters":       {strings.Repeat("a", 32), ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			err := validateJWTSecret(c.secret)
			if c.want == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error with %q", err, c.want)
			}
			if c.secret != "" && strings.Contains(err.Error(), c.secret) {
				t.Fatal("the error prints the secret")
			}
		})
	}
}

// The shipped config/config.yaml must not take the place of JWT_SECRET.
func TestLoad_ShippedConfigFile(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(dir) })
	t.Setenv("ARCANA_JWT_SECRET", "")

	t.Setenv("JWT_SECRET", testJWTSecret)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.JWT.Secret != testJWTSecret {
		t.Fatal("JWT_SECRET is not the signing secret")
	}
	if cfg.JWT.Issuer != "arcana-cloud" || cfg.Server.Port != 8080 {
		t.Fatalf("config file was not read: %+v", cfg.JWT.Issuer)
	}

	t.Setenv("JWT_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("the server would start without a signing secret")
	}
}
