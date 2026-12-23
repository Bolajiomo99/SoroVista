package config_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/config"
)

func ExampleSourceMode() {
	for _, mode := range []config.SourceMode{config.ModeRPC, config.ModeSoroTrail} {
		cfg := config.Config{SourceMode: mode}
		fmt.Printf("%s: uses database = %t\n", mode, cfg.UsesDatabase())
	}
	// Output:
	// rpc: uses database = true
	// sorotrail: uses database = false
}
