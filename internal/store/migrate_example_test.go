package store

import "fmt"

// In production, pass a Postgres connection URL such as
// "postgres://user:pass@localhost:5432/sorovista?sslmode=disable".
// Migrate is idempotent and safe to call on every startup.
func ExampleMigrate() {
	// An empty URL fails immediately before opening any connection.
	if err := Migrate(""); err != nil {
		fmt.Println(err)
	}
	// Output:
	// migrate: database URL must not be empty
}
