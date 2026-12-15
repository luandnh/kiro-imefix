package main

import (
	"fmt"
	"strconv"
	"time"
)

// Environment variables that configure kiro-imefix. Command-line arguments are
// never parsed by kiro-imefix, so they all reach the wrapped program unchanged.
const (
	envCommand   = "KIRO_IMEFIX_COMMAND"    // program to run (default kiro-cli)
	envMode      = "KIRO_IMEFIX_MODE"       // split | coalesce | off
	envDelayMS   = "KIRO_IMEFIX_DELAY_MS"   // delay between writes in split mode
	envKeepDummy = "KIRO_IMEFIX_KEEP_DUMMY" // 1/true: do not drop U+202F
	envDebug     = "KIRO_IMEFIX_DEBUG"      // file that receives raw input events
)

type config struct {
	command   string
	mode      string
	delay     time.Duration
	dropDummy bool
	debugPath string
}

func loadConfig(getenv func(string) string) (config, error) {
	c := config{
		command:   "kiro-cli",
		mode:      "split",
		delay:     2 * time.Millisecond,
		dropDummy: true,
		debugPath: getenv(envDebug),
	}
	if v := getenv(envCommand); v != "" {
		c.command = v
	}
	if v := getenv(envMode); v != "" {
		if v != "split" && v != "coalesce" && v != "off" {
			return c, fmt.Errorf("%s: want split, coalesce or off, got %q", envMode, v)
		}
		c.mode = v
	}
	if v := getenv(envDelayMS); v != "" {
		ms, err := strconv.ParseFloat(v, 64)
		if err != nil || ms < 0 {
			return c, fmt.Errorf("%s: want a non-negative number, got %q", envDelayMS, v)
		}
		c.delay = time.Duration(ms * float64(time.Millisecond))
	}
	if v := getenv(envKeepDummy); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return c, fmt.Errorf("%s: want a boolean, got %q", envKeepDummy, v)
		}
		c.dropDummy = !b
	}
	return c, nil
}
