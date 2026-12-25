package main

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

// Go diagnostics can contain either file.go:line: message or
// file.go:line:column: message. The path capture also handles drive letters
// on Windows and colons earlier in a path.
var buildRE = regexp.MustCompile(`^(.+?\.go):([0-9]+)(?::([0-9]+))?:(.*)$`)

func colorizeDiagnostic(line string) string {
	ending := ""
	switch {
	case strings.HasSuffix(line, "\r\n"):
		ending = "\r\n"
		line = strings.TrimSuffix(line, ending)
	case strings.HasSuffix(line, "\n"):
		ending = "\n"
		line = strings.TrimSuffix(line, ending)
	case strings.HasSuffix(line, "\r"):
		ending = "\r"
		line = strings.TrimSuffix(line, ending)
	}

	matches := buildRE.FindStringSubmatch(line)
	if len(matches) == 0 {
		return line + ending
	}

	location := matches[2]
	if matches[3] != "" {
		location += ":" + matches[3]
	}
	return sgrBoldBlue(matches[1]) + ":" + sgrBoldRed(location) + ":" + matches[4] + ending
}

func colorizeStream(in io.Reader, out io.Writer) error {
	reader := bufio.NewReader(in)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			if _, writeErr := io.WriteString(out, colorizeDiagnostic(line)); writeErr != nil {
				return writeErr
			}
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}
