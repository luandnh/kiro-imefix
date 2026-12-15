package main

import (
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadConfigDefaults(t *testing.T) {
	c, err := loadConfig(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.command != "kiro-cli" || c.mode != "split" || c.delay != 2*time.Millisecond || !c.dropDummy {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestLoadConfigOverrides(t *testing.T) {
	c, err := loadConfig(env(map[string]string{
		envCommand: "vim", envMode: "coalesce", envDelayMS: "0.5", envKeepDummy: "true", envDebug: "/tmp/x",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.command != "vim" || c.mode != "coalesce" || c.delay != 500*time.Microsecond || c.dropDummy || c.debugPath != "/tmp/x" {
		t.Fatalf("unexpected config: %+v", c)
	}
}

func TestLoadConfigInvalid(t *testing.T) {
	for _, m := range []map[string]string{
		{envMode: "bogus"}, {envDelayMS: "-1"}, {envDelayMS: "x"}, {envKeepDummy: "maybe"},
	} {
		if _, err := loadConfig(env(m)); err == nil {
			t.Errorf("want error for %v", m)
		}
	}
}
