// Package db is the only place SQL text lives. Operations are plain parameterised
// queries (queries.go), generic reorders, or short multi-step routines
// (routines.go) rather than stored procedures. Every value travels as a bound
// parameter and the operation name always comes from code, never from a request.
package db

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Row map[string]any

type DB struct{ Pool *pgxpool.Pool }

// func New(ctx context.Context, url string, maxConns int32, statementTimeout time.Duration) (*DB, error) {
// 	cfg, err := pgxpool.ParseConfig(url)
// 	if err != nil {
// 		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
// 	}
// 	cfg.MaxConns = maxConns
// 	cfg.MaxConnIdleTime = 30 * time.Second
// 	cfg.ConnConfig.ConnectTimeout = 5 * time.Second
// 	cfg.ConnConfig.RuntimeParams["application_name"] = "sbi-cms-backend"
// 	cfg.ConnConfig.RuntimeParams["statement_timeout"] = fmt.Sprint(statementTimeout.Milliseconds())

// 	pool, err := pgxpool.NewWithConfig(ctx, cfg)
// 	if err != nil {
// 		return nil, err
// 	}
// 	return &DB{Pool: pool}, nil
// }

// New creates a new database connection pool to PostgreSQL.
// Parses DATABASE_URL connection string, configures pool size and timeouts.
// Sets application_name and statement_timeout in runtime parameters.
// Performs initial ping to verify connectivity; lazy connections mean database can be down at startup.
// Returns error if URL is invalid or initial connection fails.
func New(ctx context.Context, url string, maxConns int32, statementTimeout time.Duration) (*DB, error) {
	log.Println("[DB] Initializing PostgreSQL connection...")

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		log.Printf("[DB] ERROR: Failed to parse DATABASE_URL: %v", err)
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}

	cfg.MaxConns = maxConns
	cfg.MaxConnIdleTime = 30 * time.Second
	cfg.ConnConfig.ConnectTimeout = 5 * time.Second

	cfg.ConnConfig.RuntimeParams["application_name"] = "sbi-cms-backend"
	cfg.ConnConfig.RuntimeParams["statement_timeout"] =
		fmt.Sprint(statementTimeout.Milliseconds())

	log.Println("[DB] Creating PostgreSQL connection pool...")

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Printf("[DB] ERROR: Failed to create connection pool: %v", err)
		return nil, fmt.Errorf("create database pool: %w", err)
	}

	// Check database connectivity
	log.Println("[DB] Checking PostgreSQL connection...")

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		log.Printf("[DB] ERROR: PostgreSQL connection failed: %v", err)

		pool.Close()

		return nil, fmt.Errorf("database connection failed: %w", err)
	}

	log.Println("[DB] SUCCESS: PostgreSQL database connected successfully!")
	log.Printf("[DB] Connection pool initialized | MaxConns: %d", cfg.MaxConns)

	return &DB{Pool: pool}, nil
}

// Close closes the database connection pool.
func (d *DB) Close() { d.Pool.Close() }

// Ping reports whether the database answers.
func (d *DB) Ping(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return d.Pool.Ping(ctx) == nil
}

// Querier is satisfied by the pool and by a transaction.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Call runs the named operation and returns all its rows. The name is one of
// a fixed set written in code (see queries.go and routines.go), never taken
// from a request, and every value travels as a bound parameter.
func (d *DB) Call(ctx context.Context, fn string, args ...any) ([]Row, error) {
	return Call(ctx, d.Pool, fn, args...)
}

// One is Call for operations that return a single row, or none.
// It returns nil when nothing matched, so callers get "not found".
func (d *DB) One(ctx context.Context, fn string, args ...any) (Row, error) {
	return One(ctx, d.Pool, fn, args...)
}

// Call looks the operation up and runs it: a plain query from queries.go, a
// reorder from reorders, or a short multi-step routine from routines.go.
func Call(ctx context.Context, q Querier, fn string, args ...any) ([]Row, error) {
	if r, ok := reorders[fn]; ok {
		return inTx(ctx, q, func(tx Querier) ([]Row, error) { return r.run(ctx, tx, args) })
	}
	if f, ok := steps[fn]; ok {
		return inTx(ctx, q, func(tx Querier) ([]Row, error) { return f(ctx, tx, args) })
	}
	if qr, ok := queries[fn]; ok {
		return qr.run(ctx, q, args)
	}
	// The public page/site payload builders are still stored functions.
	sql, err := statement(fn, len(args))
	if err != nil {
		return nil, err
	}
	return run(ctx, q, sql, args...)
}

// One is Call for operations returning a single row or none.
// Returns nil if no rows found or if the row is all NULL (not found).
func One(ctx context.Context, q Querier, fn string, args ...any) (Row, error) {
	rows, err := Call(ctx, q, fn, args...)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	row := rows[0]
	for _, v := range row {
		if v != nil {
			return row, nil
		}
	}
	return nil, nil
}

// run executes one statement and converts every value to the dashboard's wire format.
func run(ctx context.Context, q Querier, sql string, args ...any) ([]Row, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	fields := rows.FieldDescriptions()
	out := make([]Row, 0)
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, err
		}
		row := make(Row, len(vals))
		for i, v := range vals {
			row[fields[i].Name] = convert(v, fields[i].DataTypeOID)
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// Scalar returns the single value of a one-column row (or nil).
// Scalar extracts the single value from a one-column row (or nil).
func Scalar(row Row) any {
	for _, v := range row {
		return v
	}
	return nil
}

// Wire shapes the dashboard was written against: bigint travels as a string
// (as node-postgres sent it), dates as YYYY-MM-DD, timestamps as UTC ISO-8601
// with milliseconds, numeric as a string.
const (
	oidInt8      = 20
	oidInt8Array = 1016
	oidDate      = 1082
)

// convert transforms database values to dashboard wire format.
// Handles: int64->string (bigint), time formatting (dates/timestamps), numeric->string,
// UUID formatting, and array recursion.
// Returns nil for null values; otherwise applies appropriate conversion per OID.
func convert(v any, oid uint32) any {
	switch x := v.(type) {
	case nil:
		return nil
	case int64:
		if oid == oidInt8 {
			return fmt.Sprint(x)
		}
		return x
	case time.Time:
		if oid == oidDate {
			return x.Format("2006-01-02")
		}
		return x.UTC().Format("2006-01-02T15:04:05.000Z")
	case pgtype.Numeric:
		if !x.Valid {
			return nil
		}
		b, err := x.MarshalJSON()
		if err != nil {
			return nil
		}
		return strings.Trim(string(b), `"`)
	case [16]byte:
		return fmt.Sprintf("%x-%x-%x-%x-%x", x[0:4], x[4:6], x[6:8], x[8:10], x[10:])
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			elem := uint32(0)
			if oid == oidInt8Array {
				elem = oidInt8
			}
			out[i] = convert(e, elem)
		}
		return out
	default:
		return v
	}
}
