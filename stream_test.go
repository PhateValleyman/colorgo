package main

import (
	"io"
	"testing"
	"time"
)

// Output without a trailing newline must be flushed promptly instead of
// being held until the line ends, and its bytes must pass through unchanged.
func TestColorizeStreamFlushesPartialLine(t *testing.T) {
	inReader, inWriter := io.Pipe()
	outReader, outWriter := io.Pipe()

	done := make(chan error, 1)
	go func() {
		done <- colorizeStream(inReader, outWriter)
	}()

	readChunk := func() string {
		t.Helper()
		buffer := make([]byte, 4096)
		type result struct {
			n   int
			err error
		}
		readDone := make(chan result, 1)
		go func() {
			n, err := outReader.Read(buffer)
			readDone <- result{n, err}
		}()
		select {
		case res := <-readDone:
			if res.err != nil && res.n == 0 {
				t.Fatalf("reading output: %v", res.err)
			}
			return string(buffer[:res.n])
		case <-time.After(5 * time.Second):
			t.Fatal("partial line was not flushed")
			return ""
		}
	}

	if _, err := io.WriteString(inWriter, "prompt: "); err != nil {
		t.Fatal(err)
	}
	if got := readChunk(); got != "prompt: " {
		t.Fatalf("partial flush = %q, want %q", got, "prompt: ")
	}

	if _, err := io.WriteString(inWriter, "answer\n"); err != nil {
		t.Fatal(err)
	}
	if got := readChunk(); got != "answer\n" {
		t.Fatalf("line remainder = %q, want %q", got, "answer\n")
	}

	// A following complete line is colored as usual.
	if _, err := io.WriteString(inWriter, "PASS\n"); err != nil {
		t.Fatal(err)
	}
	if got, want := readChunk(), sgrBoldGreen("PASS")+"\n"; got != want {
		t.Fatalf("colored line = %q, want %q", got, want)
	}

	if err := inWriter.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("colorizeStream() error = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("colorizeStream did not finish")
	}
}
