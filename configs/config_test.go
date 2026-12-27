package configs

import (
	"fmt"
	"strings"
	"testing"
)

var requiredEnv = map[string]string{
	"DATABASE_POSTGRES__HOST":     "db.test",
	"DATABASE_POSTGRES__PORT":     "5432",
	"DATABASE_POSTGRES__DATABASE": "product",
	"DATABASE_POSTGRES__USERNAME": "product",
	"DATABASE_POSTGRES__PASSWORD": "SENTINEL",
}

func TestLoadConfigReportsEveryMissingKey(t *testing.T) {
	for name := range requiredEnv {
		t.Setenv(name, "") // an empty variable counts as unset
	}

	_, err := LoadConfig()
	if err == nil {
		t.Fatal("want an error")
	}
	for name := range requiredEnv {
		if !strings.Contains(err.Error(), name+": required") {
			t.Errorf("%s is not reported in:\n%v", name, err)
		}
	}
}

func TestLoadConfig(t *testing.T) {
	for name, value := range requiredEnv {
		t.Setenv(name, value)
	}
	t.Setenv("DATABASE_POSTGRES__AUTO_MIGRATION", "true")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.DatabasePostgres.AutoMigration {
		t.Error("DATABASE_POSTGRES__AUTO_MIGRATION is ignored")
	}
	if got := cfg.DatabasePostgres.Password.Reveal(); got != "SENTINEL" {
		t.Errorf("password = %q", got)
	}
	if out := fmt.Sprintf("%+v", cfg); strings.Contains(out, "SENTINEL") {
		t.Errorf("printing the config leaks the password: %s", out)
	}
}

func TestLoadConfigRejectsSharedPort(t *testing.T) {
	for name, value := range requiredEnv {
		t.Setenv(name, value)
	}
	t.Setenv("GRPC_PORT", "50050")
	t.Setenv("ADMIN_PORT", "50050")

	if _, err := LoadConfig(); err == nil || !strings.Contains(err.Error(), "ADMIN_PORT") {
		t.Errorf("err = %v, want ADMIN_PORT rejected", err)
	}
}
