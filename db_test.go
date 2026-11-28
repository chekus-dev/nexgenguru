package main

import (
	"testing"
	"time"
)

func TestDatabasePoolConfigFromEnvDefaultsAndOverrides(t *testing.T) {
	t.Setenv("DB_MAX_OPEN_CONNS", "")
	t.Setenv("DB_MAX_IDLE_CONNS", "")
	t.Setenv("DB_CONN_MAX_LIFETIME", "")

	config, err := databasePoolConfigFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if config != (databasePoolConfig{maxOpenConns: 10, maxIdleConns: 5, connMaxLifetime: 30 * time.Minute}) {
		t.Fatalf("default config = %+v", config)
	}

	t.Setenv("DB_MAX_OPEN_CONNS", "20")
	t.Setenv("DB_MAX_IDLE_CONNS", "10")
	t.Setenv("DB_CONN_MAX_LIFETIME", "45m")
	config, err = databasePoolConfigFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if config != (databasePoolConfig{maxOpenConns: 20, maxIdleConns: 10, connMaxLifetime: 45 * time.Minute}) {
		t.Fatalf("configured pool = %+v", config)
	}
}

func TestDatabasePoolConfigFromEnvRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name        string
		maxOpen     string
		maxIdle     string
		maxLifetime string
	}{
		{name: "zero open connections", maxOpen: "0", maxIdle: "0", maxLifetime: "30m"},
		{name: "idle exceeds open", maxOpen: "2", maxIdle: "3", maxLifetime: "30m"},
		{name: "invalid lifetime", maxOpen: "10", maxIdle: "5", maxLifetime: "soon"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("DB_MAX_OPEN_CONNS", test.maxOpen)
			t.Setenv("DB_MAX_IDLE_CONNS", test.maxIdle)
			t.Setenv("DB_CONN_MAX_LIFETIME", test.maxLifetime)

			if _, err := databasePoolConfigFromEnv(); err == nil {
				t.Fatal("expected invalid pool config to return an error")
			}
		})
	}
}
