package dm

import (
	"bytes"
	"database/sql/driver"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestLobValues(t *testing.T) {
	text := strings.Repeat("达梦🙂", lobChunk)
	data := bytes.Repeat([]byte{0, 1, 0xff}, lobChunk)
	for _, test := range []struct {
		name string
		src  any
		want driver.Value
	}{
		{"null", nil, nil},
		{"text", "达梦", "达梦"},
		{"bytes", []byte{0, 0xff}, []byte{0, 0xff}},
		{"empty clob", &testClob{}, ""},
		{"empty blob", &testBlob{}, []byte{}},
		{"unicode clob", &testClob{data: []rune(text), short: 7}, text},
		{"binary blob", &testBlob{data: data, short: 11}, data},
	} {
		t.Run(test.name, func(t *testing.T) {
			var v lobValue
			if err := v.Scan(test.src); err != nil {
				t.Fatal(err)
			}
			got, err := v.Value()
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("value of %T differs from the source", test.src)
			}
			if err := v.Scan(nil); err != nil {
				t.Fatal(err)
			}
			got, err = v.Value()
			if err != nil || got != nil {
				t.Fatalf("NULL after a non-NULL field = %v, %v", got, err)
			}
		})
	}
}

func TestLobErrors(t *testing.T) {
	cause := errors.New("connection closed")
	for _, test := range []struct {
		src  any
		want error
	}{
		{42, errLobType},
		{&testClob{lengthErr: cause}, cause},
		{&testBlob{lengthErr: cause}, cause},
		{&testClob{data: []rune("text"), readErr: cause}, cause},
		{&testBlob{data: []byte("data"), readErr: cause}, cause},
		{&testClob{data: []rune("text"), readErr: io.EOF}, io.ErrUnexpectedEOF},
		{&testBlob{data: []byte("data"), readErr: io.EOF}, io.ErrUnexpectedEOF},
	} {
		var v lobValue
		if err := v.Scan(test.src); !errors.Is(err, test.want) {
			t.Errorf("scanning %T = %v, want %v", test.src, err, test.want)
		}
	}
}

func TestLobBytesDoNotAlias(t *testing.T) {
	src := []byte("data")
	var v lobValue
	if err := v.Scan(src); err != nil {
		t.Fatal(err)
	}
	src[0] = 'x'
	got, err := v.Value()
	if err != nil || string(got.([]byte)) != "data" {
		t.Fatalf("scanned bytes changed with the source: %v, %v", got, err)
	}
}

// testClob uses one-based character positions, as the native driver does.
type testClob struct {
	data               []rune
	short              int
	lengthErr, readErr error
}

func (c *testClob) GetLength() (int64, error) {
	return int64(len(c.data)), c.lengthErr
}

func (c *testClob) ReadString(pos, length int) (string, error) {
	if c.readErr != nil {
		return "", c.readErr
	}
	if pos < 1 || pos > len(c.data) || length > lobChunk {
		return "", io.ErrUnexpectedEOF
	}
	if c.short > 0 {
		length = min(length, c.short)
	}
	return string(c.data[pos-1 : min(pos-1+length, len(c.data))]), nil
}

// testBlob uses one-based byte positions, as the native driver does.
type testBlob struct {
	data               []byte
	short              int
	lengthErr, readErr error
}

func (b *testBlob) GetLength() (int64, error) {
	return int64(len(b.data)), b.lengthErr
}

func (b *testBlob) ReadAt(pos int, dest []byte) (int, error) {
	if b.readErr != nil {
		return 0, b.readErr
	}
	if pos < 1 || pos > len(b.data) || len(dest) > lobChunk {
		return 0, io.ErrUnexpectedEOF
	}
	if b.short > 0 {
		dest = dest[:min(len(dest), b.short)]
	}
	return copy(dest, b.data[pos-1:]), nil
}
