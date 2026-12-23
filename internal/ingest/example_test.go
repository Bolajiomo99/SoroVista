package ingest_test

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/sorotrail/sorovista/internal/decode"
	"github.com/sorotrail/sorovista/internal/ingest"
	"github.com/sorotrail/sorovista/internal/rpc"
	"github.com/sorotrail/sorovista/internal/store"
)

func ExampleNew() {
	var client rpc.Client
	var st store.Store
	var dec decode.Decoder
	opts := ingest.Options{
		RetentionLedgers: 1000,
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ingester := ingest.New(client, st, dec, opts, logger)
	fmt.Printf("%T\n", ingester)

	// Output:
	// *ingest.Ingester
}
