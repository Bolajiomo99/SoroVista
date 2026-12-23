package metrics_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/metrics"
)

func ExampleNew() {
	m := metrics.New()
	if m != nil {
		fmt.Println("Metrics initialized")
	}
	// Output:
	// Metrics initialized
}
