package retention_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/sorotrail/sorovista/internal/retention"
)

// stopAfterFirstSweep is a Pruner that ends the run once it has been asked to
// prune, so the example finishes instead of waiting for the next interval.
type stopAfterFirstSweep struct{ stop context.CancelFunc }

func (p stopAfterFirstSweep) PruneEvents(_ context.Context, olderThan time.Time) (int64, error) {
	fmt.Println("cutoff:", time.Since(olderThan).Round(time.Hour), "ago")
	p.stop()
	return 3, nil
}

// A Sweeper deletes events older than its horizon, once at start and then on
// a fixed interval, until the context is cancelled.
func ExampleSweeper() {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := retention.New(stopAfterFirstSweep{stop}, 30*24*time.Hour, log, nil)

	fmt.Println("run error:", s.Run(ctx))
	// Output:
	// cutoff: 720h0m0s ago
	// run error: <nil>
}
