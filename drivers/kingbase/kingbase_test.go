package kingbase

import (
	"errors"
	"strings"
	"testing"

	"github.com/xo/dburl"
	"github.com/xo/usql/drivers"
	"kingbase.com/gokb"
)

func TestErrors(t *testing.T) {
	u := &dburl.URL{SchemeName: "kingbase"}
	for _, code := range []string{"28P01", "28000", "42501"} {
		native := &gokb.Error{Severity: "ERROR", Code: gokb.ErrorCode(code), Message: "test error", Detail: "test detail", Hint: "test hint"}
		cause := errors.Join(errors.New("opening"), native)
		wrapped := drivers.WrapErr("kingbase", cause)
		if got := drivers.SQLState(wrapped); got != code {
			t.Errorf("SQLSTATE = %q, want %q", got, code)
		}
		if got := drivers.IsPasswordErr(u, wrapped); got != strings.HasPrefix(code, "28") {
			t.Errorf("password error for %s = %v", code, got)
		}
		if !errors.Is(wrapped, native) {
			t.Fatal("the native error was lost")
		}
		verbose := drivers.ErrVerbose(wrapped, "SELECT 1")
		for _, want := range []string{code, native.Detail, native.Hint} {
			if !strings.Contains(verbose, want) {
				t.Errorf("verbose error %q lacks %q", verbose, want)
			}
		}
	}
	if drivers.IsPasswordErr(u, errors.New("connection refused")) {
		t.Fatal("a connection error was treated as a wrong password")
	}
}
