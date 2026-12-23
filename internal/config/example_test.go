package config_test

import (
	"fmt"
	"os"

	"github.com/sorotrail/sorovista/internal/config"
)

func ExampleNetworkByName() {
	if net := config.NetworkByName("testnet"); net != nil {
		fmt.Println(net.Name)
	}
	// Output:
	// testnet
}

func ExampleLoad() {
	// The default (standalone) mode stores events itself, so it needs a database.
	os.Setenv("DATABASE_URL", "postgres://localhost/sorovista")
	defer os.Unsetenv("DATABASE_URL")

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("error: %v\n", err)
		return
	}

	// Verify configuration loaded successfully
	fmt.Println(cfg.HTTPAddr != "")
	// Output:
	// true
}
