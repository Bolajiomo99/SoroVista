package reqid_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"

	"github.com/sorotrail/sorovista/internal/reqid"
)

func ExampleMiddleware() {
	handler := reqid.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := reqid.From(r)
		fmt.Printf("Request ID present: %t\n", id != "")
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(reqid.Header, "0123456789abcdef")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	fmt.Println(rec.Header().Get(reqid.Header))
	// Output:
	// Request ID present: true
	// 0123456789abcdef
}

func ExampleNew() {
	id := reqid.New()

	// Verify the ID is a 16-character hex string.
	matched, _ := regexp.MatchString(`^[0-9a-f]{16}$`, id)
	fmt.Println(matched)

	// Output:
	// true
}

func ExampleFrom() {
	// Behind the middleware, From returns the ID the caller sent in
	// X-Request-ID; the middleware also echoes it on the response.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(reqid.Header, "test-req-id")

	rec := httptest.NewRecorder()
	handler := reqid.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(reqid.From(r))
	}))
	handler.ServeHTTP(rec, req)

	fmt.Println(rec.Header().Get(reqid.Header))
	// Output:
	// test-req-id
	// test-req-id
}
