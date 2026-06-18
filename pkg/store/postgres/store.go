package postgres

import (
	"context"
	"database/sql"
	"strconv"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"go.rtnl.ai/x/dsn"
)

var tracer = otel.Tracer("go.rtnl.ai/endeavor/store/postgres")

// Store implements the store.Store interface for a Postgres backend.
type Store struct {
	readonly bool
	conn     *sql.DB
}

// Tx implements [txn.Txn] using a Postgres [database/sql.Tx]. Pass the same context into [Store.BeginTx] that
// your handler or job already uses for tracing. After that, SQL from [Tx.Query], [Tx.QueryRow],
// and [Tx.Exec] is executed with that trace. [Tx.Span] adds a child span for one logical store
// operation; defer the returned [teltrace.SpanEnd] with a success message and the error.
type Tx struct {
	tx   *sql.Tx
	conn *sql.Conn
	ctx  context.Context
	opts *sql.TxOptions
}

func Open(uri *dsn.DSN) (_ *Store, err error) {
	// Check the configuration
	if uri.Provider != dsn.Postgres {
		return nil, errors.ErrUnknownScheme
	}

	var (
		connStr string
		opts    *PostgresOptions
	)
	if connStr, opts, err = ConnectionOptions(uri); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), initializeTimeout)
	defer cancel()

	s := &Store{readonly: uri.Options.ReadOnly()}
	if s.conn, err = sql.Open("pgx", connStr); err != nil {
		return nil, errors.Fmt("could not connect to postgres: %w", err)
	}

	// Apply any options to the connection string.
	s.conn.SetMaxIdleConns(opts.MaxIdleConns)
	s.conn.SetMaxOpenConns(opts.MaxOpenConns)
	s.conn.SetConnMaxLifetime(opts.ConnMaxLifetime)
	s.conn.SetConnMaxIdleTime(opts.ConnMaxIdleTime)

	// Ping the database to ensure the connection is valid
	if err = s.conn.Ping(); err != nil {
		s.conn.Close()
		return nil, errors.Fmt("could not ping postgres: %w", err)
	}

	// Ensure the database has the latest schema
	if err = s.InitializeSchema(ctx); err != nil {
		s.conn.Close()
		return nil, errors.Fmt("could not initialize schema: %w", err)
	}

	// Initialize dashboard summary refreshed timestamp
	if refreshedDashboardSummary == nil {
		refreshedDashboardSummary = &refreshedTime{}
	}

	return s, nil
}

//===========================================================================
// Store methods
//===========================================================================

func (s *Store) Close() error {
	s.conn.Close()
	s.conn = nil
	return nil
}

// ExecContext runs a one-off DDL/maintenance statement outside the normal ORM
// path. Mirrors [sql.DB.ExecContext] on this Store's connection.
func (s *Store) ExecContext(ctx context.Context, query string, args ...any) (result sql.Result, err error) {
	return s.conn.ExecContext(ctx, query, args...)
}

func (s *Store) Begin(ctx context.Context, opts *sql.TxOptions) (txn.Txn, error) {
	return s.BeginTx(ctx, opts)
}

// BeginTx opens a transaction and starts an OpenTelemetry span named store.transaction
// as a child of ctx. Use the request (or job) context so this transaction appears under
// the caller's trace.
func (s *Store) BeginTx(ctx context.Context, opts *sql.TxOptions) (_ *Tx, err error) {
	var span trace.Span
	ctx, span = tracer.Start(ctx, "store.transaction")

	attributes := []attribute.KeyValue{
		semconv.DBSystemNamePostgreSQL,
	}

	if opts != nil {
		attributes = append(attributes, attribute.Bool("txn.readonly", opts.ReadOnly))
		attributes = append(attributes, attribute.String("txn.isolation", opts.Isolation.String()))
	} else {
		attributes = append(attributes, attribute.Bool("txn.readonly", false))
	}

	span.SetAttributes(attributes...)

	// Enforce read-only constraint if store is read-only and options are passed in.
	if s.readonly && (opts != nil && !opts.ReadOnly) {
		span.SetStatus(codes.Error, "write transaction attempted on read-only database")
		span.End()
		return nil, errors.ErrReadOnly
	}

	// Ensure a transaction is started on a single connection from the pool.
	var conn *sql.Conn
	if conn, err = s.conn.Conn(ctx); err != nil {
		span.SetAttributes(attribute.String("err", err.Error()))
		span.SetStatus(codes.Error, "could not get connection")
		span.End()
		return nil, err
	}

	var tx *sql.Tx
	if tx, err = conn.BeginTx(ctx, opts); err != nil {
		conn.Close()
		span.SetAttributes(attribute.String("err", err.Error()))
		span.SetStatus(codes.Error, "could not begin transaction")
		span.End()
		return nil, err
	}

	return &Tx{conn: conn, tx: tx, ctx: ctx, opts: opts}, nil
}

//===========================================================================
// Tx methods
//===========================================================================

var (
	ReadOpts  = &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelReadCommitted}
	WriteOpts = &sql.TxOptions{ReadOnly: false, Isolation: sql.LevelReadCommitted}
)

func (t *Tx) Commit() (err error) {
	// Ensure the connection is returned to the pool.
	defer t.conn.Close()

	span := trace.SpanFromContext(t.ctx)
	if !span.IsRecording() {
		err = t.tx.Commit()
		span.End()
		return err
	}

	defer span.End()
	if err = t.tx.Commit(); err != nil {
		span.SetAttributes(attribute.String("err", err.Error()))
		span.SetStatus(codes.Error, "could not commit transaction")
		return err
	}

	span.SetStatus(codes.Ok, "transaction committed")
	return err
}

func (t *Tx) Rollback() (err error) {
	// Ensure the connection is returned to the pool.
	defer t.conn.Close()

	span := trace.SpanFromContext(t.ctx)
	if !span.IsRecording() {
		err = t.tx.Rollback()
		span.End()
		return err
	}

	defer span.End()
	if err = t.tx.Rollback(); err != nil {
		span.SetAttributes(attribute.String("err", err.Error()))
		span.SetStatus(codes.Error, "could not rollback transaction")
		return err
	}

	span.SetStatus(codes.Ok, "transaction rolled back")
	return err
}

func (t *Tx) Query(query string, args ...any) (rows *sql.Rows, err error) {
	// NOTE: this is a helper method and should not be traced. Maintains context
	// for tracing purposes.
	return t.tx.QueryContext(t.ctx, query, args...)
}

func (t *Tx) QueryRow(query string, args ...any) *sql.Row {
	// NOTE: this is a helper method and should not be traced. Maintains context
	// for tracing purposes.
	return t.tx.QueryRowContext(t.ctx, query, args...)
}

func (t *Tx) Exec(query string, args ...any) (result sql.Result, err error) {
	// NOTE: this is a helper method and should not be traced. Maintains context
	// for tracing purposes.
	return t.tx.ExecContext(t.ctx, query, args...)
}

// Span starts store.<name> as a child of the current transaction context. The returned
// spanEnd uses the same okMsg/error contract as tracing.SpanEnd in
// go.rtnl.ai/endeavor/pkg/telemetry/tracing. Until spanEnd runs, queries on this Tx use
// the child span's context.
func (t *Tx) Span(name string, attributes ...attribute.KeyValue) (trace.Span, teltrace.SpanEnd) {
	parentCtx := t.ctx
	var sp trace.Span
	var end teltrace.SpanEnd
	t.ctx, sp, end = teltrace.StartSpan(parentCtx, tracer, "store."+name,
		trace.WithAttributes(attributes...))
	return sp, func(okMsg string, err error) {
		end(okMsg, err)
		t.ctx = parentCtx
	}
}

// ===========================================================================
// Database Helpers
// ===========================================================================

func dbe(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return errors.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return errors.ErrAlreadyExists
		case "23503":
			return errors.ErrDBReference
		case "23502":
			return errors.ErrNotNull
		case "23000", "23514":
			return errors.ErrConstraint
		case "23001":
			return errors.ErrDeleteRestricted
		case "25006":
			return errors.ErrReadOnly
		}
	}

	return errors.Fmt("pgx error: %w", err)
}

type PostgresOptions struct {
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

var defaultOptions = map[string]string{
	"sslmode":                   "prefer",
	"connect_timeout":           "60",
	"fallback_application_name": "endeavor",
}

func ConnectionOptions(databaseURL *dsn.DSN) (connStr string, opts *PostgresOptions, err error) {
	// Make a copy of the database URL to avoid modifying the original.
	dsn := databaseURL.Clone()
	if dsn.Options == nil {
		dsn.Options = make(map[string]string, 0)
	}

	// Add default parameter configuration if not provided.
	for key, value := range defaultOptions {
		if _, ok := dsn.Options[key]; !ok {
			dsn.Options[key] = value
		}
	}

	// Add the application name to the options.
	// NOTE: because ServiceName() calls config.Get() it must be called in this method
	// instead of when the package is initialized to ensure the environment is correct.
	if _, ok := dsn.Options["application_name"]; !ok {
		if serviceName := telemetry.ServiceName(); serviceName != "" {
			dsn.Options["application_name"] = serviceName
		}
	}

	// Parse the options into a PostgresOptions struct.
	opts = &PostgresOptions{
		MaxIdleConns:    128,
		MaxOpenConns:    512,
		ConnMaxLifetime: 60 * time.Minute,
		ConnMaxIdleTime: 6 * time.Minute,
	}

	if val, ok := dsn.Options["max_idle_conns"]; ok {
		if opts.MaxIdleConns, err = strconv.Atoi(val); err != nil {
			return "", nil, errors.Fmt("could not parse max idle conns: %w", err)
		}
		delete(dsn.Options, "max_idle_conns")
	}

	if val, ok := dsn.Options["max_open_conns"]; ok {
		if opts.MaxOpenConns, err = strconv.Atoi(val); err != nil {
			return "", nil, errors.Fmt("could not parse max open conns: %w", err)
		}
		delete(dsn.Options, "max_open_conns")
	}

	if val, ok := dsn.Options["conn_max_lifetime"]; ok {
		if opts.ConnMaxLifetime, err = time.ParseDuration(val); err != nil {
			return "", nil, errors.Fmt("could not parse conn max lifetime: %w", err)
		}
		delete(dsn.Options, "conn_max_lifetime")
	}

	if val, ok := dsn.Options["conn_max_idle_time"]; ok {
		if opts.ConnMaxIdleTime, err = time.ParseDuration(val); err != nil {
			return "", nil, errors.Fmt("could not parse conn max idle time: %w", err)
		}
		delete(dsn.Options, "conn_max_idle_time")
	}

	return dsn.String(), opts, nil
}
