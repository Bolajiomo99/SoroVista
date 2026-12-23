package sorotrailsource

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
)

func ExampleSource() {
	indexer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			fmt.Fprintln(w, `{"status":"ok","checks":{}}`)
		case "/stats":
			fmt.Fprintln(w, `{"last_ingested_ledger":42}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer indexer.Close()

	src := New(indexer.URL, indexer.Client())
	status := src.Status(context.Background())
	fmt.Printf("SoroTrail source healthy: %t (latest ledger %d)\n",
		status.Healthy, status.LatestLedger)
	// Output: SoroTrail source healthy: true (latest ledger 42)
}
