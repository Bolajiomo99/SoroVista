package metrics

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"time"
)

func ExampleMetrics() {
	m := New()
	m.RecordPoll(true, 250*time.Millisecond)
	m.RecordEvents(3)

	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))

	for _, line := range strings.Split(rec.Body.String(), "\n") {
		if strings.HasPrefix(line, "sorovista_events_ingested_total") ||
			strings.HasPrefix(line, `sorovista_polls_total{outcome="ok"}`) {
			fmt.Println(line)
		}
	}
	// Output:
	// sorovista_events_ingested_total 3
	// sorovista_polls_total{outcome="ok"} 1
}

func ExampleNew() {
	m := New()
	fmt.Println(m != nil)
	// Output:
	// true
}
