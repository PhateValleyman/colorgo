package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestColorizeDiagnostic(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "line only",
			in:   "./main.go:12: undefined: missing\n",
			want: sgrBoldBlue("./main.go") + ":" + sgrBoldRed("12") + ": undefined: missing\n",
		},
		{
			name: "line and column",
			in:   "pkg/source.go:12:4: syntax error\n",
			want: sgrBoldBlue("pkg/source.go") + ":" + sgrBoldRed("12:4") + ": syntax error\n",
		},
		{
			name: "windows drive path and CRLF",
			in:   "C:\\work\\source.go:12:4: syntax error\r\n",
			want: sgrBoldBlue("C:\\work\\source.go") + ":" + sgrBoldRed("12:4") + ": syntax error\r\n",
		},
		{
			name: "path with spaces",
			in:   "/work space/source.go:7: message\n",
			want: sgrBoldBlue("/work space/source.go") + ":" + sgrBoldRed("7") + ": message\n",
		},
		{
			name: "source path mentioned in message",
			in:   "main.go:1: see other.go:2:3 for details\n",
			want: sgrBoldBlue("main.go") + ":" + sgrBoldRed("1") + ": see other.go:2:3 for details\n",
		},
		{
			name: "plain output unchanged",
			in:   "FAIL\t./pkg [build failed]\n",
			want: "FAIL\t./pkg [build failed]\n",
		},
		{
			name: "unterminated line unchanged",
			in:   "last output without newline",
			want: "last output without newline",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := colorizeDiagnostic(tt.in); got != tt.want {
				t.Fatalf("colorizeDiagnostic() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestColorizeStreamPreservesLongUnmatchedLine(t *testing.T) {
	input := strings.Repeat("x", 128*1024) + "\nlast line"
	var output bytes.Buffer
	if err := colorizeStream(strings.NewReader(input), &output); err != nil {
		t.Fatalf("colorizeStream() error = %v", err)
	}
	if got := output.String(); got != input {
		t.Fatalf("colorizeStream() changed output: got %d bytes, want %d", len(got), len(input))
	}
}

func TestIsColorizingCommand(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want bool
	}{
		{args: nil, want: false},
		{args: []string{"version"}, want: false},
		{args: []string{"build", "./..."}, want: true},
		{args: []string{"test", "-json", "./..."}, want: true},
		{args: []string{"install", "./cmd/..."}, want: true},
	} {
		if got := isColorizingCommand(tt.args); got != tt.want {
			t.Errorf("isColorizingCommand(%q) = %t, want %t", tt.args, got, tt.want)
		}
	}
}
