//go:build linux || windows || darwin

// Package dm defines and registers the native Dameng driver.
//
// Build: linux || windows || darwin
//
// See: https://eco.dameng.com/document/dm/zh-cn/pm/go-rogramming-guide.html
//
// The driver uses the official 8.1.5.88 source archive, built on 2026-09-23.
// The vendor publishes archives rather than Go module releases or a public
// issue tracker. The bootstrap installs the pinned source into .drivers/dm.
// It adds Darwin support by copying the vendor's Linux cipher implementation.
// The driver registers database/sql and initializes its own translations.
// It needs no client library. Its Unix security implementation imports plugin.
// The vendor source and its license stay outside Git.
package dm

import (
	"errors"
	"strconv"
	"strings"

	"dm" // DRIVER
	"github.com/xo/usql/drivers"
)

func init() {
	drivers.Register("dm", drivers.Driver{
		ColumnTypes: dest,
		Err: func(err error) (string, string) {
			var e *dm.DmError
			if errors.As(err, &e) {
				return errorFields(e)
			}
			return "", err.Error()
		},
		ErrVerbose: func(err error, _ string) string {
			var e *dm.DmError
			if !errors.As(err, &e) {
				return ""
			}
			code, message := errorFields(e)
			return drivers.Verbose(code, message)
		},
		IsPasswordErr: func(err error) bool {
			var e *dm.DmError
			return errors.As(err, &e) && e.ErrCode == -2501
		},
	})
}

// errorFields keeps the native translation and any detail of the server.
func errorFields(e *dm.DmError) (string, string) {
	code := strconv.FormatInt(int64(e.ErrCode), 10)
	return code, strings.TrimPrefix(e.Error(), "Error "+code+": ")
}
