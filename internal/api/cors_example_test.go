package api_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/sorotrail/sorovista/internal/api"
)

func ExampleCORSConfig() {
	cfg := api.CORSConfig{Origins: []string{"https://app.example.com"}}

	fmt.Println(cfg.Allowed("https://app.example.com"))
	fmt.Println(cfg.Allowed("https://evil.example.com"))
	fmt.Println(cfg.Allowed(""))

	// Output:
	// true
	// false
	// false
}

func ExampleCORSMiddleware() {
	cfg := api.CORSConfig{
		Origins: []string{"https://explorer.example"},
	}

	// Wrap an ordinary HTTP handler with the CORS middleware.
	h := api.CORSMiddleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/events", nil)
	req.Header.Set("Origin", "https://explorer.example")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	fmt.Println(rec.Header().Get("Access-Control-Allow-Origin"))
	// Output:
	// https://explorer.example
}
