package store

import (
	"context"
	"fmt"

	"github.com/sorotrail/sorovista/internal/config"
)

// In production, pass a valid Postgres connection URL such as
// "postgres://user:pass@localhost:5432/sorovista?sslmode=disable".
// Non-zero pool fields on cfg override pgxpool defaults.
func ExampleNewPostgres() {
	cfg := &config.Config{
		PoolMaxOpenConns: 10,
		PoolMaxIdleConns: 2,
	}

	// An invalid URL fails during parsing before opening any connection.
	pg, err := NewPostgres(context.Background(), "://invalid-url", cfg)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer pg.Close()
	// Output:
	// parsing postgres URL: cannot parse `://invalid-url`: failed to parse as keyword/value (invalid keyword/value)
}
