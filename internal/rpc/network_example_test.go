package rpc_test

import (
	"context"
	"fmt"

	"github.com/sorotrail/sorovista/internal/rpc"
)

// Network is the answer to getNetwork; its passphrase identifies the network,
// and NetworkName turns a well-known one into a short label.
func ExampleNetwork() {
	node := fakeNode(`{"passphrase":"Test SDF Network ; September 2015","protocolVersion":21}`)
	defer node.Close()

	n, err := rpc.NewHTTPClient(node.URL, nil).GetNetwork(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(rpc.NetworkName(n.Passphrase), n.ProtocolVersion)
	// Output: testnet 21
}
