package config_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/config"
)

// ExampleNetwork resolves a Network from the environment: NETWORK picks the
// preset, and RPC_URL overrides only its endpoint.
func ExampleNetwork() {
	env := map[string]string{
		"NETWORK": "mainnet",
		"RPC_URL": "https://rpc.example.com",
	}

	// In production the lookup function is os.Getenv.
	network, err := config.ParseNetwork(func(key string) string { return env[key] })
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("name:", network.Name)
	fmt.Println("passphrase:", network.Passphrase)
	fmt.Println("rpc:", network.RPCURL)
	// Output:
	// name: mainnet
	// passphrase: Public Global Stellar Network ; September 2015
	// rpc: https://rpc.example.com
}
