//go:build linux || windows || darwin

package dm

import (
	"errors"
	"strings"
	"testing"

	"dm"
	"github.com/xo/dburl"
	"github.com/xo/usql/drivers"
)

func TestNativeErrors(t *testing.T) {
	u := &dburl.URL{SchemeName: "dm"}
	for _, code := range []int32{-2501, -2106, -2007} {
		native := &dm.DmError{ErrCode: code, ErrText: "native test error"}
		wrapped := drivers.WrapErr("dm", errors.Join(errors.New("opening"), native))
		if got := drivers.IsPasswordErr(u, wrapped); got != (code == -2501) {
			t.Errorf("password error for %d = %v", code, got)
		}
		if !errors.Is(wrapped, native) {
			t.Fatal("the native error was lost")
		}
		if got := drivers.SQLState(wrapped); got != "" {
			t.Errorf("native error number became SQLSTATE %q", got)
		}
		wantCode, wantMessage := errorFields(native)
		verbose := drivers.ErrVerbose(wrapped, "SELECT 1")
		if !strings.Contains(verbose, wantCode) || !strings.Contains(verbose, wantMessage) {
			t.Errorf("verbose error lacks native fields: %q", verbose)
		}
	}
	if drivers.IsPasswordErr(u, errors.New("connection refused")) {
		t.Fatal("a connection error was treated as a wrong password")
	}
}

func TestNativeLobValues(t *testing.T) {
	for _, src := range []any{dm.NewClob("达梦🙂"), dm.NewBlob([]byte{0, 0xff})} {
		var v lobValue
		if err := v.Scan(src); err != nil {
			t.Fatalf("scanning %T: %v", src, err)
		}
		got, err := v.Value()
		if err != nil {
			t.Fatal(err)
		}
		switch got := got.(type) {
		case string:
			if got != "达梦🙂" {
				t.Fatalf("CLOB = %q", got)
			}
		case []byte:
			if len(got) != 2 || got[0] != 0 || got[1] != 0xff {
				t.Fatalf("BLOB = %v", got)
			}
		default:
			t.Fatalf("large field stayed native: %T", got)
		}
	}
}
