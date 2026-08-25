package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	for _, key := range []string{"APP_ADDR", "APP_DATABASE", "APP_SESSION_SECRET"} {
		os.Unsetenv(key)
	}
	c := Load()
	if c.Addr == "" || c.DatabasePath == "" || c.SessionSecret == "" {
		t.Fatalf("defaults=%+v", c)
	}
	if c.WorkerIntervalSeconds < 1 {
		t.Fatal("worker interval invalid")
	}
}
func TestLoadEnvironment(t *testing.T) {
	os.Setenv("APP_ADDR", ":9090")
	os.Setenv("APP_DATABASE", "custom.db")
	os.Setenv("APP_SESSION_SECRET", "secret")
	t.Cleanup(func() { os.Unsetenv("APP_ADDR"); os.Unsetenv("APP_DATABASE"); os.Unsetenv("APP_SESSION_SECRET") })
	c := Load()
	if c.Addr != ":9090" || c.DatabasePath != "custom.db" || c.SessionSecret != "secret" {
		t.Fatalf("env=%+v", c)
	}
}
