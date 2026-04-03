// Package resp implements the REdis Serialization Protocol (RESP2).
//
// Wire format quick reference:
//   +OK\r\n                    simple string
//   -ERR message\r\n           error
//   :42\r\n                    integer
//   $6\r\nfoobar\r\n           bulk string (length-prefixed)
//   $-1\r\n                    null bulk string (RESP nil)
//   *2\r\n$3\r\nfoo\r\n...    array
package resp

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

// Value represents any RESP value.
type Value struct {
	Type    byte   // '+', '-', ':', '$', '*'
	Str     string // used for simple strings, errors, bulk strings
	Integer int64  // used for integers
	Array   []Value
	IsNil   bool // true for null bulk strings / null arrays
}

// String returns a human-readable representation, useful for debugging.
func (v Value) String() string {
	switch v.Type {
	case '+':
		return v.Str
	case '-':
		return "ERR " + v.Str
	case ':':
		return strconv.FormatInt(v.Integer, 10)
	case '$':
		if v.IsNil {
			return "<nil>"
		}
		return v.Str
	case '*':
		if v.IsNil {
			return "<nil array>"
		}
		return fmt.Sprintf("%v", v.Array)
	}
	return ""
}

// Reader parses RESP values from an io.Reader.
type Reader struct {
	r *bufio.Reader
}

func NewReader(r io.Reader) *Reader {
	return &Reader{r: bufio.NewReader(r)}
}

// Read parses the next RESP value from the stream.
func (r *Reader) Read() (Value, error) {
	// Read the type byte
	b, err := r.r.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch b {
	case '+':
		return r.readSimpleString()
	case '-':
		return r.readError()
	case ':':
		return r.readInteger()
	case '$':
		return r.readBulkString()
	case '*':
		return r.readArray()
	default:
		// redis-cli sends inline commands (plain text, no type prefix) for simple cases.
		// We prepend the byte we already consumed and parse the line as a space-separated command.
		return r.readInline(b)
	}
}

func (r *Reader) readLine() (string, error) {
	line, err := r.r.ReadString('\n')
	if err != nil {
		return "", err
	}
	// Strip \r\n
	if len(line) < 2 {
		return "", fmt.Errorf("resp: line too short: %q", line)
	}
	return line[:len(line)-2], nil
}

func (r *Reader) readSimpleString() (Value, error) {
	line, err := r.readLine()
	if err != nil {
		return Value{}, err
	}
	return Value{Type: '+', Str: line}, nil
}

func (r *Reader) readError() (Value, error) {
	line, err := r.readLine()
	if err != nil {
		return Value{}, err
	}
	return Value{Type: '-', Str: line}, nil
}

func (r *Reader) readInteger() (Value, error) {
	line, err := r.readLine()
	if err != nil {
		return Value{}, err
	}
	n, err := strconv.ParseInt(line, 10, 64)
	if err != nil {
		return Value{}, fmt.Errorf("resp: invalid integer %q", line)
	}
	return Value{Type: ':', Integer: n}, nil
}

func (r *Reader) readBulkString() (Value, error) {
	line, err := r.readLine()
	if err != nil {
		return Value{}, err
	}
	length, err := strconv.Atoi(line)
	if err != nil {
		return Value{}, fmt.Errorf("resp: invalid bulk string length %q", line)
	}
	// Null bulk string: $-1\r\n
	if length == -1 {
		return Value{Type: '$', IsNil: true}, nil
	}
	// Read exactly `length` bytes plus the trailing \r\n
	buf := make([]byte, length+2)
	if _, err := io.ReadFull(r.r, buf); err != nil {
		return Value{}, fmt.Errorf("resp: reading bulk string body: %w", err)
	}
	return Value{Type: '$', Str: string(buf[:length])}, nil
}

func (r *Reader) readArray() (Value, error) {
	line, err := r.readLine()
	if err != nil {
		return Value{}, err
	}
	count, err := strconv.Atoi(line)
	if err != nil {
		return Value{}, fmt.Errorf("resp: invalid array length %q", line)
	}
	if count == -1 {
		return Value{Type: '*', IsNil: true}, nil
	}
	arr := make([]Value, count)
	for i := range arr {
		arr[i], err = r.Read()
		if err != nil {
			return Value{}, fmt.Errorf("resp: reading array element %d: %w", i, err)
		}
	}
	return Value{Type: '*', Array: arr}, nil
}

// readInline handles commands sent without RESP framing, e.g. "PING\r\n" or "SET foo bar\r\n".
// `first` is the byte already consumed before we knew it was inline.
func (r *Reader) readInline(first byte) (Value, error) {
	rest, err := r.readLine()
	if err != nil {
		return Value{}, err
	}
	line := string(first) + rest

	// Split on spaces into tokens
	var tokens []Value
	start := 0
	inToken := false
	for i := 0; i <= len(line); i++ {
		if i == len(line) || line[i] == ' ' {
			if inToken {
				tokens = append(tokens, Value{Type: '$', Str: line[start:i]})
				inToken = false
			}
		} else {
			if !inToken {
				start = i
				inToken = true
			}
		}
	}
	return Value{Type: '*', Array: tokens}, nil
}
