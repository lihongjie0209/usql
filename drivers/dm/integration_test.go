//go:build linux || windows || darwin

package dm

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"dm"
	"github.com/xo/dbmeta"
	"github.com/xo/dburl"
	"github.com/xo/tblfmt"
)

// TestLiveLobs reads native large fields while the result set is open.
// It uses the server of USQL_TEST_URL and creates only its own table.
func TestLiveLobs(t *testing.T) {
	raw := os.Getenv("USQL_TEST_URL")
	if raw == "" {
		t.Skip("USQL_TEST_URL is not set")
	}
	u, err := dburl.Parse(raw)
	if err != nil {
		t.Fatal("USQL_TEST_URL is not a database URL")
	}
	if u.SchemeName != "dm" {
		t.Skip("USQL_TEST_URL is not a Dameng database")
	}
	db, err := dburl.Open(raw)
	if err != nil {
		t.Fatal("opening the Dameng test database")
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("closing the test database: %v", err)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	table := fmt.Sprintf("USQL_DM_LOB_%d", time.Now().UnixNano())
	if _, err := db.ExecContext(ctx, "CREATE TABLE "+table+" (ID INT, C CLOB, B BLOB)"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := db.ExecContext(context.Background(), "DROP TABLE "+table); err != nil {
			t.Errorf("dropping the test table: %v", err)
		}
	}()
	text := strings.Repeat("达梦🙂", lobChunk)
	data := bytes.Repeat([]byte{0, 1, 0xff}, lobChunk)
	for i, values := range [][]any{
		{dm.NewClob(text), dm.NewBlob(data)},
		{nil, nil},
		{dm.NewClob(""), dm.NewBlob([]byte{})},
	} {
		if _, err := db.ExecContext(ctx, "INSERT INTO "+table+" VALUES (?, ?, ?)", i, values[0], values[1]); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := db.QueryContext(ctx, "SELECT C, B FROM "+table+" ORDER BY ID")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("closing the test rows: %v", err)
		}
	}()
	cols, err := rows.ColumnTypes()
	if err != nil {
		t.Fatal(err)
	}
	want := [][]any{{text, data}, {nil, nil}, {"", []byte{}}}
	var n int
	for rows.Next() {
		values := make([]any, len(cols))
		for i, col := range cols {
			if values[i], err = dest(col); err != nil {
				t.Fatal(err)
			}
		}
		if err := rows.Scan(values...); err != nil {
			t.Fatal(err)
		}
		if n >= len(want) {
			t.Fatal("the query returned an extra row")
		}
		for i, v := range values {
			var got any
			switch v := v.(type) {
			case *lobValue:
				got, err = v.Value()
			case *any:
				got = *v
			default:
				t.Fatalf("column %s has destination %T", cols[i].DatabaseTypeName(), v)
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want[n][i]) {
				t.Errorf("row %d column %s: value differs from the inserted field (got %T, want %T)", n, cols[i].Name(), got, want[n][i])
			}
		}
		n++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if n != len(want) {
		t.Fatalf("read %d rows, want %d", n, len(want))
	}
	for _, format := range []string{"aligned", "unaligned"} {
		rows, err := db.QueryContext(ctx, "SELECT B FROM "+table+" ORDER BY ID")
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		err = tblfmt.EncodeAll(&out, rows, map[string]string{
			"format": format, "tuples_only": "on", "null": "<null>",
		}, tblfmt.WithColumnTypesFunc(dest), tblfmt.WithBytesFormat(dbmeta.Dameng.FormatBinary))
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
		for i := range lines {
			lines[i] = strings.TrimSpace(lines[i])
		}
		if !reflect.DeepEqual(lines, []string{`\x` + hex.EncodeToString(data), "<null>", `\x`}) {
			t.Errorf("%s output did not preserve binary hex, NULL and empty values", format)
		}
	}
}
