package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func ExampleRateLimitConfig() {
	cfg := RateLimitConfig{RPS: 10, Burst: 20}
	fmt.Println(NewRateLimiter(cfg) != nil)

	// Zero RPS or Burst disables rate limiting: NewRateLimiter returns
	// nil, so callers can mount the middleware unconditionally.
	fmt.Println(NewRateLimiter(RateLimitConfig{}) == nil)

	// Output:
	// true
	// true
}

func ExampleRateLimiter() {
	// A burst of two with a negligible refill rate: the first two
	// requests from a client pass, the third is rejected with 429.
	limiter := NewRateLimiter(RateLimitConfig{RPS: 0.001, Burst: 2})
	handler := limiter.Middleware(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

	for range 3 {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/events", nil))
		fmt.Println(rec.Code)
	}

	// Output:
	// 200
	// 200
	// 429
}

func ExampleNewRateLimiter() {
	// A zero config means rate limiting is off: NewRateLimiter returns nil.
	fmt.Println(NewRateLimiter(RateLimitConfig{}) == nil)

	// One request per second per client, with room for a burst of one.
	limiter := NewRateLimiter(RateLimitConfig{RPS: 1, Burst: 1})
	handler := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
		req.RemoteAddr = "203.0.113.7:4321"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		fmt.Println(rec.Code)
	}
	// Output:
	// true
	// 204
	// 429
}
