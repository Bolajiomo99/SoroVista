package rpc_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/sorotrail/sorovista/internal/rpc"
)

// node starts a fake Stellar RPC node that answers every call with result,
// and returns a client pointed at it plus a function that stops the node.
func node(result string) (*rpc.HTTPClient, func()) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"jsonrpc":"2.0","id":1,"result":%s}`, result)
	}))
	return rpc.NewHTTPClient(srv.URL, srv.Client()), srv.Close
}

// GetEventsResult is one page of getEvents. When the node returns a cursor,
// pass it back in Pagination to fetch the next page.
func ExampleGetEventsResult() {
	client, stop := node(`{
		"events": [{"id": "0000000000012345-0000000001", "type": "contract", "ledger": 1200, "contractId": "CABC"}],
		"latestLedger": 1210,
		"cursor": "0000000000012345-0000000001"
	}`)
	defer stop()

	page, err := client.GetEvents(context.Background(), rpc.GetEventsRequest{
		StartLedger: 1200,
		Pagination:  &rpc.Pagination{Limit: rpc.DefaultEventsLimit},
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("events:", len(page.Events), "latest ledger:", page.LatestLedger)
	fmt.Println("next cursor:", page.Cursor)
	// Output:
	// events: 1 latest ledger: 1210
	// next cursor: 0000000000012345-0000000001
}

// LatestLedger is the getLatestLedger response: the ledger the node has most
// recently closed.
func ExampleLatestLedger() {
	client, stop := node(`{"id": "abc123", "protocolVersion": 23, "sequence": 1210}`)
	defer stop()

	ledger, err := client.GetLatestLedger(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("sequence:", ledger.Sequence, "protocol:", ledger.ProtocolVersion)
	// Output:
	// sequence: 1210 protocol: 23
}

// Health is the getHealth response. LedgerRetentionWindow says how far back
// the node still serves events, which is how far back standalone mode can
// backfill when it starts.
func ExampleHealth() {
	client, stop := node(`{"status": "healthy", "latestLedger": 1210, "oldestLedger": 1, "ledgerRetentionWindow": 17280}`)
	defer stop()

	health, err := client.GetHealth(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("status:", health.Status)
	fmt.Println("retention window:", health.LedgerRetentionWindow, "ledgers")
	// Output:
	// status: healthy
	// retention window: 17280 ledgers
}
