package resp

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

// Writer serializes RESP values to an io.Writer.
type Writer struct {
	w *bufio.Writer
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{w: bufio.NewWriter(w)}
}

func (w *Writer) Write(v Value) error {
	if err := w.writeValue(v); err != nil {
		return err
	}
	return w.w.Flush()
}

func (w *Writer) writeValue(v Value) error {
	switch v.Type {
	case '+':
		return w.writeSimpleString(v.Str)
	case '-':
		return w.writeError(v.Str)
	case ':':
		return w.writeInteger(v.Integer)
	case '$':
		if v.IsNil {
			return w.writeNullBulkString()
		}
		return w.writeBulkString(v.Str)
	case '*':
		if v.IsNil {
			return w.writeNullArray()
		}
		return w.writeArray(v.Array)
	default:
		return fmt.Errorf("resp: unknown value type %q", v.Type)
	}
}

func (w *Writer) writeSimpleString(s string) error {
	_, err := fmt.Fprintf(w.w, "+%s\r\n", s)
	return err
}

func (w *Writer) writeError(s string) error {
	_, err := fmt.Fprintf(w.w, "-%s\r\n", s)
	return err
}

func (w *Writer) writeInteger(n int64) error {
	_, err := fmt.Fprintf(w.w, ":%s\r\n", strconv.FormatInt(n, 10))
	return err
}

func (w *Writer) writeBulkString(s string) error {
	_, err := fmt.Fprintf(w.w, "$%d\r\n%s\r\n", len(s), s)
	return err
}

func (w *Writer) writeNullBulkString() error {
	_, err := fmt.Fprint(w.w, "$-1\r\n")
	return err
}

func (w *Writer) writeArray(arr []Value) error {
	if _, err := fmt.Fprintf(w.w, "*%d\r\n", len(arr)); err != nil {
		return err
	}
	for _, v := range arr {
		if err := w.writeValue(v); err != nil {
			return err
		}
	}
	return nil
}

func (w *Writer) writeNullArray() error {
	_, err := fmt.Fprint(w.w, "*-1\r\n")
	return err
}

// Helper constructors so call sites don't need to build Value{} manually.

func SimpleString(s string) Value   { return Value{Type: '+', Str: s} }
func Error(s string) Value          { return Value{Type: '-', Str: s} }
func Integer(n int64) Value         { return Value{Type: ':', Integer: n} }
func BulkString(s string) Value     { return Value{Type: '$', Str: s} }
func NilValue() Value               { return Value{Type: '$', IsNil: true} }
func Array(vals ...Value) Value     { return Value{Type: '*', Array: vals} }

// WrongType is the standard Redis error for type mismatches.
func WrongType() Value {
	return Error("WRONGTYPE Operation against a key holding the wrong kind of value")
}

// Err wraps an error message in the standard Redis error format.
func Err(msg string) Value { return Error("ERR " + msg) }

// OK is the standard success response.
var OK = SimpleString("OK")
