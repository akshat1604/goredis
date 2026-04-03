package resp_test

import (
	"strings"
	"testing"

	"github.com/akshatpandey/goredis/internal/resp"
)

func TestReader(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    resp.Value
		wantErr bool
	}{
		{
			name:  "simple string",
			input: "+OK\r\n",
			want:  resp.Value{Type: '+', Str: "OK"},
		},
		{
			name:  "error",
			input: "-ERR something went wrong\r\n",
			want:  resp.Value{Type: '-', Str: "ERR something went wrong"},
		},
		{
			name:  "integer",
			input: ":42\r\n",
			want:  resp.Value{Type: ':', Integer: 42},
		},
		{
			name:  "negative integer",
			input: ":-1\r\n",
			want:  resp.Value{Type: ':', Integer: -1},
		},
		{
			name:  "bulk string",
			input: "$6\r\nfoobar\r\n",
			want:  resp.Value{Type: '$', Str: "foobar"},
		},
		{
			name:  "empty bulk string",
			input: "$0\r\n\r\n",
			want:  resp.Value{Type: '$', Str: ""},
		},
		{
			name:  "null bulk string",
			input: "$-1\r\n",
			want:  resp.Value{Type: '$', IsNil: true},
		},
		{
			name: "array of bulk strings",
			input: "*3\r\n$3\r\nSET\r\n$3\r\nfoo\r\n$3\r\nbar\r\n",
			want: resp.Value{
				Type: '*',
				Array: []resp.Value{
					{Type: '$', Str: "SET"},
					{Type: '$', Str: "foo"},
					{Type: '$', Str: "bar"},
				},
			},
		},
		{
			name:  "empty array",
			input: "*0\r\n",
			want:  resp.Value{Type: '*', Array: []resp.Value{}},
		},
		{
			name:  "null array",
			input: "*-1\r\n",
			want:  resp.Value{Type: '*', IsNil: true},
		},
		{
			name:  "inline PING",
			input: "PING\r\n",
			want: resp.Value{
				Type:  '*',
				Array: []resp.Value{{Type: '$', Str: "PING"}},
			},
		},
		{
			name:  "inline command with args",
			input: "SET foo bar\r\n",
			want: resp.Value{
				Type: '*',
				Array: []resp.Value{
					{Type: '$', Str: "SET"},
					{Type: '$', Str: "foo"},
					{Type: '$', Str: "bar"},
				},
			},
		},
		{
			name:    "invalid integer",
			input:   ":abc\r\n",
			wantErr: true,
		},
		{
			name:    "truncated bulk string",
			input:   "$5\r\nhi\r\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := resp.NewReader(strings.NewReader(tt.input))
			got, err := r.Read()

			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil (value: %v)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			assertValuesEqual(t, tt.want, got)
		})
	}
}

func assertValuesEqual(t *testing.T, want, got resp.Value) {
	t.Helper()
	if want.Type != got.Type {
		t.Errorf("Type: want %q got %q", want.Type, got.Type)
		return
	}
	if want.IsNil != got.IsNil {
		t.Errorf("IsNil: want %v got %v", want.IsNil, got.IsNil)
		return
	}
	if want.IsNil {
		return
	}
	switch want.Type {
	case '+', '-', '$':
		if want.Str != got.Str {
			t.Errorf("Str: want %q got %q", want.Str, got.Str)
		}
	case ':':
		if want.Integer != got.Integer {
			t.Errorf("Integer: want %d got %d", want.Integer, got.Integer)
		}
	case '*':
		if len(want.Array) != len(got.Array) {
			t.Errorf("Array length: want %d got %d", len(want.Array), len(got.Array))
			return
		}
		for i := range want.Array {
			assertValuesEqual(t, want.Array[i], got.Array[i])
		}
	}
}
