package api_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"

	"github.com/sorotrail/sorovista/internal/api"
	"github.com/sorotrail/sorovista/internal/source"
)

// emptySource is a source.EventSource with nothing in it. It is enough to
// construct a server and to serve the endpoints that do not read events.
type emptySource struct{}

func (emptySource) ListContracts(context.Context, source.ContractQuery) (source.ContractPage, error) {
	return source.ContractPage{}, nil
}

func (emptySource) ListEvents(context.Context, source.EventQuery) (source.EventPage, error) {
	return source.EventPage{}, nil
}

func (emptySource) GetEvent(context.Context, string) (source.Event, error) {
	return source.Event{}, source.ErrNotFound
}

func (emptySource) ContractStats(context.Context, string) (source.ContractStats, error) {
	return source.ContractStats{}, nil
}

func (emptySource) EventBuckets(context.Context, source.BucketQuery) (source.BucketSeries, error) {
	return source.BucketSeries{}, nil
}

func (emptySource) Stats(context.Context) (source.Stats, error) {
	return source.Stats{}, nil
}

func (emptySource) Status(context.Context) source.Status {
	return source.Status{Healthy: true}
}

func ExampleNewBroker() {
	broker := api.NewBroker()
	fmt.Println(broker != nil)
	// Output:
	// true
}

func ExampleNew() {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := api.New(emptySource{}, log)

	// Routes returns the API router; cmd/sorovista mounts it under /api.
	req := httptest.NewRequest(http.MethodGet, "/version", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	fmt.Println(rec.Code)
	// Output:
	// 200
}
func ExampleNewBrokerWithBuffer() {
	broker := api.NewBrokerWithBuffer(128)
	fmt.Printf("Subscriber count: %d\n", broker.SubscriberCount())
	// Output:
	// Subscriber count: 0
}

func ExampleBucketQueryFromRequest() {
	req, err := http.NewRequest(http.MethodGet, "/api/events/buckets?interval=1h&from=2024-01-01T00:00:00Z&to=2024-01-02T00:00:00Z", nil)
	if err != nil {
		panic(err)
	}

	q, err := api.BucketQueryFromRequest(req)
	if err != nil {
		fmt.Println("err:", err)
		return
	}

	fmt.Printf("interval: %s\n", q.Interval)
	// Output:
	// interval: 1h0m0s
}

// exampleSource stands in for a real event source. /version never reads from
// the source, so the embedded interface can stay nil.
type exampleSource struct{ source.EventSource }

func ExampleServer() {
	srv := api.New(exampleSource{}, slog.New(slog.DiscardHandler))

	req := httptest.NewRequest(http.MethodGet, "/version", http.NoBody)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	fmt.Println(rec.Code)
	fmt.Print(rec.Body.String())
	// Output:
	// 200
	// {"version":"dev","commit":"none","build_date":"unknown"}
}

func ExampleEventQueryFromRequest() {
	req, err := http.NewRequest(http.MethodGet, "/api/events?limit=10&type=contract", nil)
	if err != nil {
		panic(err)
	}

	q, err := api.EventQueryFromRequest(req)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Limit: %d\nType: %s\n", q.Limit, q.Type)
	// Output:
	// Limit: 10
	// Type: contract
}

func ExampleNewRateLimiter() {
	limiter := api.NewRateLimiter(api.RateLimitConfig{RPS: 10, Burst: 20})
	fmt.Println(limiter != nil)
	// Output:
	// true
}
