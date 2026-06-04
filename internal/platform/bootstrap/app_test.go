package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pollavar-back/internal/platform/config"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestNewAppReturnsHandlerWithMemoryRepository(t *testing.T) {
	app, err := NewApp(context.Background(), config.Config{AppEnv: "test"})
	if err != nil {
		t.Fatalf("NewApp returned error: %v", err)
	}
	defer app.Close()

	if app.Handler == nil {
		t.Fatal("NewApp should return a handler")
	}

	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("ping status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if recorder.Body.String() != "pong" {
		t.Fatalf("ping body = %q, want %q", recorder.Body.String(), "pong")
	}
}

func TestNewAppReturnsHandlerWithPostgresRepository(t *testing.T) {
	app, err := NewApp(context.Background(), config.Config{
		AppEnv:      "test",
		DatabaseURL: "postgres://pollavar:pollavar@localhost:5432/pollavar?sslmode=disable",
	})
	if err != nil {
		t.Fatalf("NewApp returned error: %v", err)
	}
	defer app.Close()

	if app.Handler == nil {
		t.Fatal("NewApp should return a handler")
	}

	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("ping status = %d, want %d", recorder.Code, http.StatusOK)
	}
}

func TestNewAppReturnsErrorForInvalidPostgresURL(t *testing.T) {
	_, err := NewApp(context.Background(), config.Config{DatabaseURL: "postgres://%zz"})
	if err == nil {
		t.Fatal("NewApp should return an error for invalid postgres url")
	}
	if !strings.Contains(err.Error(), "create postgres pool") {
		t.Fatalf("err = %v, want create postgres pool context", err)
	}
}

func TestPGXPoolQueryerDelegatesQuery(t *testing.T) {
	expectedRows := &bootstrapRows{}
	var gotQuery string
	var gotArgs []any
	pool := &bootstrapPool{
		rows: expectedRows,
		onQuery: func(query string, args []any) {
			gotQuery = query
			gotArgs = args
		},
	}
	queryer := pgxPoolQueryer{pool: pool}

	rows, err := queryer.Query(context.Background(), "SELECT 1", "arg")
	if err != nil {
		t.Fatalf("Query returned error: %v", err)
	}
	if rows != expectedRows {
		t.Fatal("Query should return delegated rows")
	}
	if gotQuery != "SELECT 1" || len(gotArgs) != 1 || gotArgs[0] != "arg" {
		t.Fatalf("delegated query = %q args = %#v", gotQuery, gotArgs)
	}
}

func TestPGXPoolQueryerDelegatesQueryRow(t *testing.T) {
	expectedRow := bootstrapRow{}
	var gotQuery string
	var gotArgs []any
	pool := &bootstrapPool{
		row: expectedRow,
		onQuery: func(query string, args []any) {
			gotQuery = query
			gotArgs = args
		},
	}
	queryer := pgxPoolQueryer{pool: pool}

	row := queryer.QueryRow(context.Background(), "SELECT 1", "arg")
	if row != expectedRow {
		t.Fatal("QueryRow should return delegated row")
	}
	if gotQuery != "SELECT 1" || len(gotArgs) != 1 || gotArgs[0] != "arg" {
		t.Fatalf("delegated query = %q args = %#v", gotQuery, gotArgs)
	}
}

func TestPGXPoolQueryerBeginsTransaction(t *testing.T) {
	expectedTx := &bootstrapTx{}
	pool := &bootstrapPool{tx: expectedTx}
	queryer := pgxPoolQueryer{pool: pool}

	tx, err := queryer.Begin(context.Background())
	if err != nil {
		t.Fatalf("Begin returned error: %v", err)
	}
	if tx == nil || !pool.began {
		t.Fatal("Begin should delegate to the pool")
	}
}

type bootstrapRows struct{}

func (bootstrapRows) Close() {}

func (bootstrapRows) Err() error {
	return nil
}

func (bootstrapRows) Next() bool {
	return false
}

func (bootstrapRows) Scan(...any) error {
	return nil
}

func (bootstrapRows) CommandTag() pgconn.CommandTag {
	return pgconn.CommandTag{}
}

func (bootstrapRows) FieldDescriptions() []pgconn.FieldDescription {
	return nil
}

func (bootstrapRows) Values() ([]any, error) {
	return nil, nil
}

func (bootstrapRows) RawValues() [][]byte {
	return nil
}

func (bootstrapRows) Conn() *pgx.Conn {
	return nil
}

type bootstrapRow struct{}

func (bootstrapRow) Scan(...any) error {
	return nil
}

type bootstrapPool struct {
	rows    pgx.Rows
	row     pgx.Row
	tx      pgx.Tx
	began   bool
	onQuery func(string, []any)
}

func (p *bootstrapPool) Begin(context.Context) (pgx.Tx, error) {
	p.began = true
	return p.tx, nil
}

func (p *bootstrapPool) Query(_ context.Context, query string, args ...any) (pgx.Rows, error) {
	p.onQuery(query, args)
	return p.rows, nil
}

func (p *bootstrapPool) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	p.onQuery(query, args)
	return p.row
}

type bootstrapTx struct{}

func (t *bootstrapTx) Begin(context.Context) (pgx.Tx, error) {
	return t, nil
}

func (t *bootstrapTx) Commit(context.Context) error {
	return nil
}

func (t *bootstrapTx) Rollback(context.Context) error {
	return nil
}

func (t *bootstrapTx) CopyFrom(context.Context, pgx.Identifier, []string, pgx.CopyFromSource) (int64, error) {
	return 0, nil
}

func (t *bootstrapTx) SendBatch(context.Context, *pgx.Batch) pgx.BatchResults {
	return nil
}

func (t *bootstrapTx) LargeObjects() pgx.LargeObjects {
	return pgx.LargeObjects{}
}

func (t *bootstrapTx) Prepare(context.Context, string, string) (*pgconn.StatementDescription, error) {
	return nil, nil
}

func (t *bootstrapTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (t *bootstrapTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return &bootstrapRows{}, nil
}

func (t *bootstrapTx) QueryRow(context.Context, string, ...any) pgx.Row {
	return bootstrapRow{}
}

func (t *bootstrapTx) Conn() *pgx.Conn {
	return nil
}
