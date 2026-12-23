package rpc_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/sorotrail/sorovista/internal/rpc"
)

// fakeNode serves one canned JSON-RPC result, standing in for a Stellar RPC node.
func fakeNode(result string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"jsonrpc":"2.0","id":1,"result":%s}`, result)
	}))
}

// Client is the interface the ingester depends on; HTTPClient satisfies it, and
// a test can supply any fake in its place.
func ExampleClient() {
	node := fakeNode(`{"id":"abc","sequence":4242,"protocolVersion":21}`)
	defer node.Close()

	var c rpc.Client = rpc.NewHTTPClient(node.URL, nil)

	ledger, err := c.GetLatestLedger(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("latest ledger:", ledger.Sequence)
	// Output: latest ledger: 4242
}

// HTTPClient talks JSON-RPC 2.0 to a node. A nil *http.Client selects one with
// DefaultTimeout.
func ExampleHTTPClient() {
	node := fakeNode(`{"status":"healthy","latestLedger":100,"oldestLedger":10,"ledgerRetentionWindow":90}`)
	defer node.Close()

	c := rpc.NewHTTPClient(node.URL, nil)

	health, err := c.GetHealth(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("status:", health.Status)
	fmt.Println("asking for json xdr:", c.JSONXDR())
	// Output:
	// status: healthy
	// asking for json xdr: true
}

func ExampleNewHTTPClient() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"status":"healthy","latestLedger":42,"oldestLedger":1,"ledgerRetentionWindow":41}}`))
	}))
	defer srv.Close()

	client := rpc.NewHTTPClient(srv.URL, srv.Client())

	health, err := client.GetHealth(context.Background())
	if err != nil {
		fmt.Printf("error: %v\n", err)
		return
	}

	fmt.Printf("status: %s, latest ledger: %d\n", health.Status, health.LatestLedger)
	// Output:
	// status: healthy, latest ledger: 42
}
