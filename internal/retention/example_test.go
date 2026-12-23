package retention_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/sorotrail/sorovista/internal/retention"
)

type dummyPruner struct{}

func (dummyPruner) PruneEvents(_ context.Context, _ time.Time) (int64, error) {
	return 10, nil
}

func ExampleNew() {
	p := dummyPruner{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	sweeper := retention.New(p, 24*time.Hour, logger, nil)
	fmt.Println(sweeper != nil)
	// Output:
	// true
}
