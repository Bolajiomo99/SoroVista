package rpcsource_test

import (
	"context"
	"fmt"

	"github.com/sorotrail/sorovista/internal/rpc"
	"github.com/sorotrail/sorovista/internal/source/rpcsource"
	"github.com/sorotrail/sorovista/internal/store"
)

// pingStore is a store whose database is reachable. Embedding the interface
// leaves every other method nil: Status only calls Ping.
type pingStore struct{ store.Store }

func (pingStore) Ping(context.Context) error { return nil }

// healthyNode is an RPC client for a node that reports itself healthy at
// ledger 1210. Status only calls GetHealth.
type healthyNode struct{ rpc.Client }

func (healthyNode) GetHealth(context.Context) (rpc.Health, error) {
	return rpc.Health{Status: "healthy", LatestLedger: 1210}, nil
}

// Source serves reads from the store and checks Stellar RPC for its status.
// Status never returns an error: an unreachable dependency shows up in the
// result instead.
func ExampleSource() {
	src := rpcsource.New(pingStore{}, healthyNode{})

	status := src.Status(context.Background())
	fmt.Println("mode:", status.Mode)
	fmt.Println("state:", status.State, "healthy:", status.Healthy)
	fmt.Println("latest ledger:", status.LatestLedger)
	// Output:
	// mode: rpc
	// state: ok healthy: true
	// latest ledger: 1210
}
