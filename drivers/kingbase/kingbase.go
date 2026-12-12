// Package kingbase defines and registers the native KingbaseES driver.
//
// See: https://www.kingbase.com.cn/download.html
//
// The driver is the official V009R003C018B0003 gokb source distributed in
// kbsync at commit 97b55683bc24 on 2026-09-15. The vendor distributes source
// archives rather than public Go module releases or an issue tracker. The
// pinned mirror supplies module metadata and platform build files. It is pure
// Go and needs no client library. Its only init registers database/sql.
// The integration tests use the supplied V8 image through dbmeta's dbrun.
package kingbase

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/xo/dburl"
	"github.com/xo/usql/drivers"
	"github.com/xo/usql/drivers/pgwire/pgshared"
	"kingbase.com/gokb" // DRIVER
)

func init() {
	drivers.Register("kingbase", drivers.Driver{
		ColumnTypes: pgshared.Dest,
		Open: func(_ context.Context, _ *dburl.URL, _, stderr func() io.Writer) (func(string, string) (*sql.DB, error), error) {
			return func(_, dsn string) (*sql.DB, error) {
				c, err := gokb.NewConnector(dsn)
				if err != nil {
					return nil, err
				}
				return sql.OpenDB(&noticeConnector{Connector: c, handler: func(e *gokb.Error) {
					_, _ = fmt.Fprintln(stderr(), e.Severity+": "+e.Message)
					if e.Hint != "" {
						_, _ = fmt.Fprintln(stderr(), "HINT: "+e.Hint)
					}
				}}), nil
			}, nil
		},
		SQLState: func(err error) string {
			var e *gokb.Error
			if errors.As(err, &e) {
				return string(e.Code)
			}
			return ""
		},
		ErrVerbose: func(err error, query string) string {
			var e *gokb.Error
			if !errors.As(err, &e) {
				return ""
			}
			number := func(s string) int { n, _ := strconv.Atoi(s); return n }
			return pgshared.Verbose(pgshared.ErrorFields{
				Severity: e.Severity, Code: string(e.Code), Message: e.Message,
				Detail: e.Detail, Hint: e.Hint, Position: number(e.Position),
				InternalPosition: number(e.InternalPosition), InternalQuery: e.InternalQuery,
				Where: e.Where, SchemaName: e.Schema, TableName: e.Table, ColumnName: e.Column,
				DataTypeName: e.DataTypeName, ConstraintName: e.Constraint,
				File: e.File, Line: number(e.Line), Routine: e.Routine,
			}, query)
		},
		Copy: copyRows,
		Err: func(err error) (string, string) {
			var e *gokb.Error
			if errors.As(err, &e) {
				return string(e.Code), e.Message
			}
			return "", err.Error()
		},
		IsPasswordErr: func(err error) bool {
			var e *gokb.Error
			return errors.As(err, &e) && strings.HasPrefix(string(e.Code), "28")
		},
	})
}

// copyRows sends typed rows with gokb's native COPY statement. gokb reports
// zero affected rows for COPY, so the count is the rows sent after commit.
func copyRows(ctx context.Context, db *sql.DB, rows *drivers.CopyRows, table drivers.CopyTable) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("beginning the copy: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.PrepareContext(ctx, gokb.CopyInSchema(table.Schema, table.Name, table.Columns...))
	if err != nil {
		return 0, fmt.Errorf("preparing the copy: %w", err)
	}
	defer func() { _ = stmt.Close() }()
	var n int64
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return 0, err
		}
		if _, err := stmt.ExecContext(ctx, values...); err != nil {
			return 0, fmt.Errorf("sending a row: %w", err)
		}
		n++
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if _, err := stmt.ExecContext(ctx); err != nil {
		return 0, fmt.Errorf("ending the copy: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("committing the copy: %w", err)
	}
	return n, nil
}

// noticeConnector sets the handler after Connect. The gokb convenience
// constructor stores a nil connector when it wraps a plain connector.
type noticeConnector struct {
	driver.Connector
	handler func(*gokb.Error)
}

func (c *noticeConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	gokb.SetNoticeHandler(conn, c.handler)
	return conn, nil
}
