// Package dm adapts native Dameng values for usql.
package dm

import (
	"bytes"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/xo/usql/drivers"
)

// characterLob is the public read interface of a Dameng CLOB.
type characterLob interface {
	GetLength() (int64, error)
	ReadString(pos, length int) (string, error)
}

// binaryLob is the public read interface of a Dameng BLOB.
type binaryLob interface {
	GetLength() (int64, error)
	ReadAt(pos int, dest []byte) (int, error)
}

// dest materializes large fields while the row and its connection are open.
func dest(col *sql.ColumnType) (any, error) {
	switch strings.ToUpper(col.DatabaseTypeName()) {
	case "CLOB", "NCLOB", "TEXT":
		return new(lobValue), nil
	case "BLOB", "IMAGE":
		// The native driver already returns bytes. Keep them visible to
		// tblfmt's binary formatter, which does not unwrap custom valuers.
		return new(any), nil
	}
	return drivers.NullSafeColumnType(col)
}

// lobValue holds a large field as a standard value that tblfmt can print.
type lobValue struct {
	v driver.Value
}

// Scan satisfies the database/sql.Scanner interface.
func (v *lobValue) Scan(src any) error {
	v.v = nil
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		v.v = x
	case []byte:
		v.v = bytes.Clone(x)
	case characterLob:
		s, err := readClob(x)
		if err != nil {
			return err
		}
		v.v = s
	case binaryLob:
		b, err := readBlob(x)
		if err != nil {
			return err
		}
		v.v = b
	default:
		return fmt.Errorf("scanning a large field from %T: %w", src, errLobType)
	}
	return nil
}

// Value satisfies the database/sql/driver.Valuer interface.
func (v lobValue) Value() (driver.Value, error) {
	return v.v, nil
}

var (
	errLobType   = errors.New("unsupported large field type")
	errLobLength = errors.New("invalid large field length")
)

// lobChunk bounds each read because the native driver uses a 32 bit length.
const lobChunk = 32 * 1024

func readClob(lob characterLob) (string, error) {
	n, err := lob.GetLength()
	if err != nil {
		return "", fmt.Errorf("reading the character field length: %w", err)
	}
	if n < 0 || n > int64(int(^uint(0)>>1))-1 {
		return "", errLobLength
	}
	var b strings.Builder
	for pos := int64(0); pos < n; {
		s, err := lob.ReadString(int(pos+1), int(min(n-pos, lobChunk)))
		if err != nil && !errors.Is(err, io.EOF) {
			return "", fmt.Errorf("reading a character field: %w", err)
		}
		count := int64(utf8.RuneCountInString(s))
		if count == 0 || count > n-pos {
			return "", io.ErrUnexpectedEOF
		}
		b.WriteString(s)
		pos += count
		if errors.Is(err, io.EOF) && pos < n {
			return "", io.ErrUnexpectedEOF
		}
	}
	return b.String(), nil
}

func readBlob(lob binaryLob) ([]byte, error) {
	n, err := lob.GetLength()
	if err != nil {
		return nil, fmt.Errorf("reading the binary field length: %w", err)
	}
	if n < 0 || n > int64(int(^uint(0)>>1))-1 {
		return nil, errLobLength
	}
	b := make([]byte, 0)
	buf := make([]byte, lobChunk)
	for pos := int64(0); pos < n; {
		count, err := lob.ReadAt(int(pos+1), buf[:min(n-pos, lobChunk)])
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("reading a binary field: %w", err)
		}
		if count <= 0 || int64(count) > min(n-pos, lobChunk) {
			return nil, io.ErrUnexpectedEOF
		}
		b = append(b, buf[:count]...)
		pos += int64(count)
		if errors.Is(err, io.EOF) && pos < n {
			return nil, io.ErrUnexpectedEOF
		}
	}
	return b, nil
}
