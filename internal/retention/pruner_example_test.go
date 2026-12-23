package retention

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"
)

// countingPruner reports a fixed number of removed rows and stops the sweeper
// after its first call. A store.Store satisfies Pruner in production.
type countingPruner struct{ cancel context.CancelFunc }

func (p countingPruner) PruneEvents(_ context.Context, _ time.Time) (int64, error) {
	defer p.cancel()
	return 42, nil
}

func ExamplePruner() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var p Pruner = countingPruner{cancel}
	removed, _ := p.PruneEvents(ctx, time.Now().Add(-30*24*time.Hour))
	fmt.Println("removed", removed, "events")

	// New wires the pruner into a sweeper; a zero horizon would disable it.
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	sweeper := New(p, 30*24*time.Hour, log, nil)
	fmt.Println("sweeper stopped cleanly:", sweeper.Run(ctx) == nil)
	// Output:
	// removed 42 events
	// sweeper stopped cleanly: true
}
