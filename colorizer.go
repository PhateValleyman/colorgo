package main

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

// Match Go source diagnostics with optional column numbers and Windows drive paths.
var buildRE = regexp.MustCompile(`^(.+?\\.go):([0-9]+)(?::([0-9]+))?:(.*)$`)

func colorizeDiagnostic(line string) string {
	body, ending := splitLineEnding(line)
	matches := buildRE.FindStringSubmatch(body)
	if len(matches) == 0 {
		return colorizeGoBuildLine(colorizeStatus(body)) + ending
	}

	location := matches[2]
	if matches[3] != "" {
		location += ":" + matches[3]
	}
	message := matches[4]
	lowerMessage := strings.ToLower(message)
	switch {
	case strings.Contains(lowerMessage, "warning:"):
		message = sgrBoldYellow(message)
	case strings.Contains(lowerMessage, "note:"):
		message = sgrBoldCyan(message)
	case strings.Contains(lowerMessage, "error:"),
		strings.Contains(lowerMessage, "syntax error"),
		strings.Contains(lowerMessage, "undefined:"):
		message = sgrBoldRed(message)
	}
	return sgrBoldBlue(matches[1]) + ":" + sgrBoldRed(location) + ":" + message + ending
}

func colorizeGoBuildLine(line string) string {
	switch {
	case strings.HasPrefix(line, "packagefile "):
		if name, path, ok := strings.Cut(strings.TrimPrefix(line, "packagefile "), " path="); ok {
			return sgrBoldCyan("packagefile") + " " + sgrBoldGreen(name) + " path=" + sgrBoldBlue(path)
		}
		return sgrBoldCyan("packagefile") + strings.TrimPrefix(line, "packagefile")
	case strings.HasPrefix(line, "modinfo "):
		return sgrBoldMagenta("modinfo") + strings.TrimPrefix(line, "modinfo")
	case strings.HasPrefix(line, "mkdir -p "),
		strings.HasPrefix(line, "cd "),
		strings.HasPrefix(line, "mv "),
		strings.HasPrefix(line, "rm -rf "):
		command, rest, _ := strings.Cut(line, " ")
		return sgrBoldGreen(command) + " " + sgrBoldBlue(rest)
	case strings.HasPrefix(line, "GOROOT="):
		if index := strings.Index(line, " "); index > 0 {
			return sgrBoldYellow(line[:index]) + line[index:]
		}
		return sgrBoldYellow(line)
	default:
		return line
	}
}

func splitLineEnding(line string) (string, string) {
	switch {
	case strings.HasSuffix(line, "\r\n"):
		return strings.TrimSuffix(line, "\r\n"), "\r\n"
	case strings.HasSuffix(line, "\n"):
		return strings.TrimSuffix(line, "\n"), "\n"
	case strings.HasSuffix(line, "\r"):
		return strings.TrimSuffix(line, "\r"), "\r"
	default:
		return line, ""
	}
}

func colorizeStatus(line string) string {
	switch {
	case strings.HasPrefix(line, "ok\t"), strings.HasPrefix(line, "ok "),
		line == "PASS", strings.HasPrefix(line, "PASS\t"),
		strings.HasPrefix(line, "--- PASS:"):
		return sgrBoldGreen(line)
	case line == "FAIL", strings.HasPrefix(line, "FAIL\t"),
		strings.HasPrefix(line, "FAIL "), strings.HasPrefix(line, "--- FAIL:"):
		return sgrBoldRed(line)
	case strings.HasPrefix(line, "?\t"), strings.HasPrefix(line, "? "),
		strings.HasPrefix(line, "=== RUN "), strings.HasPrefix(line, "=== PAUSE "),
		strings.HasPrefix(line, "=== CONT "):
		return sgrBoldCyan(line)
	case strings.HasPrefix(line, "--- SKIP:"):
		return sgrBoldYellow(line)
	default:
		return line
	}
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
