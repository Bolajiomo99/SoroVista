package source_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/source"
)

func ExampleSanitizeDetail() {
	msg := "connect to postgres://user:secret@localhost:5432/db failed"
	sanitized := source.SanitizeDetail(msg)
	fmt.Println(sanitized)
	// Output:
	// connect to postgres://REDACTED@localhost:5432/db failed
}
