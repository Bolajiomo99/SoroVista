package rpc

import "fmt"

func ExampleNetworkName() {
	// Example getting network name from passphrase
	name := NetworkName("Test SDF Network ; September 2015")
	fmt.Println(name)

	// Output:
	// testnet
}
