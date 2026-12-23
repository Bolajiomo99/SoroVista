package ingest

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/sorotrail/sorovista/internal/rpc"
	"github.com/sorotrail/sorovista/internal/source"
)

// printPublisher prints each event it is handed. A real publisher, such as the
// SSE broker, must hand events off without blocking the ingest loop.
type printPublisher struct{}

func (printPublisher) Publish(events []source.Event) {
	for _, e := range events {
		fmt.Println("published", e.ID, "from", e.ContractID)
	}
}

func ExampleEventPublisher() {
	var p EventPublisher = printPublisher{}
	p.Publish([]source.Event{{ID: "0000000100-0000000001", ContractID: "CABC", Ledger: 100}})
	// Output: published 0000000100-0000000001 from CABC
}

// cancelAfterPublish stops the ingester once the first batch has been stored.
type cancelAfterPublish struct{ cancel context.CancelFunc }

func (c cancelAfterPublish) Publish([]source.Event) { c.cancel() }

func ExampleIngester() {
	client := &mockRPC{
		latest: 100,
		responses: []rpc.GetEventsResult{{
			Events: []rpc.Event{{
				ID:         "0000000100-0000000001",
				Type:       "contract",
				Ledger:     100,
				ContractID: "CABC",
				Topic:      []string{"transfer"},
				Value:      "amount",
			}},
			LatestLedger: 100,
		}},
	}
	st := newMockStore()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ing := New(client, st, passthroughDecoder{}, Options{
		PollInterval:     time.Second,
		RetentionLedgers: 50,
	}, log).WithPublisher(cancelAfterPublish{cancel})

	// Run polls until the context is cancelled, which a clean shutdown does.
	if err := ing.Run(ctx); err != nil {
		fmt.Println("run failed:", err)
		return
	}
	fmt.Println("stored events:", st.storedCount())
	// Output: stored events: 1
}
