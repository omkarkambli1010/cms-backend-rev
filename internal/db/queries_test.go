package db

import (
	"context"
	"os"
	"sort"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestQueriesPrepare asks Postgres to parse and plan every inline query, which
// catches bad syntax, unknown tables/columns and type mismatches without
// running anything. Set DATABASE_URL to a migrated database to run it.
func TestQueriesPrepare(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()

	names := make([]string, 0, len(queries))
	for n := range queries {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		qr := queries[n]
		for _, sql := range []string{qr.SQL, qr.Pre} {
			if sql == "" {
				continue
			}
			if _, err := conn.Conn().Prepare(ctx, "q", sql); err != nil {
				t.Errorf("%s: %v", n, err)
				continue
			}
			_ = conn.Conn().Deallocate(ctx, "q")
		}
	}
}
