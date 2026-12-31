package main

import (
	"bufio"
	"io"
	"path"
	"regexp"
	"strings"
)

// Match Go source diagnostics with optional column numbers and Windows drive paths.
var buildRE = regexp.MustCompile(`^(.+?\.go):([0-9]+)(?::([0-9]+))?:(.*)$`)
var shellTokenRE = regexp.MustCompile(`\s+|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|[^\s]+`)
var elapsedPrefixRE = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?s)( # )`)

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
		record := strings.TrimPrefix(line, "packagefile ")
		if name, path, ok := strings.Cut(record, "="); ok {
			return sgrBoldCyan("packagefile") + " " + sgrBoldGreen(name) + "=" + sgrBoldBlue(path)
		}
		return sgrBoldCyan("packagefile") + " " + sgrBoldGreen(record)
	case strings.HasPrefix(line, "modinfo "):
		return sgrBoldMagenta("modinfo") + strings.TrimPrefix(line, "modinfo")
	case strings.HasPrefix(line, "GOROOT="):
		return colorizeShellCommand(line)
	default:
		return colorizeShellCommand(line)
	}
}

// colorizeVendorOutputLine highlights the verbose module and package listing
// emitted by `go mod vendor -v` without changing unrelated output.
func colorizeVendorOutputLine(line string) string {
	body, ending := splitLineEnding(line)
	fields := strings.Fields(body)
	switch {
	case len(fields) >= 3 && fields[0] == "#" &&
		(strings.HasPrefix(fields[2], "v") || fields[2] == "=>"):
		return sgrBoldMagenta(body) + ending
	case len(fields) >= 2 && fields[0] == "##":
		return sgrBoldCyan(body) + ending
	case len(fields) == 1 && looksLikePath(fields[0]):
		return sgrBoldBlue(body) + ending
	default:
		return colorizeDiagnostic(line)
	}
}

// colorizeShellCommand highlights recognized Go -x shell trace commands without
// changing spacing, quoting, arguments, or unrecognized output.
func colorizeShellCommand(line string) string {
	prefix := ""
	commandLine := line
	if match := elapsedPrefixRE.FindStringIndex(line); match != nil {
		prefix = sgrBoldCyan(line[:match[1]])
		commandLine = line[match[1]:]
	}
	if strings.HasPrefix(commandLine, "# ") {
		commandLine = strings.TrimPrefix(commandLine, "# ")
		prefix += "# "
	}

	indices := shellTokenRE.FindAllStringIndex(commandLine, -1)
	if len(indices) == 0 {
		return line
	}
	var words []int
	for i, span := range indices {
		if !isWhitespace(commandLine[span[0]:span[1]]) {
			words = append(words, i)
		}
	}
	if len(words) == 0 {
		return line
	}

	commandWord := -1
	for _, tokenIndex := range words {
		token := commandLine[indices[tokenIndex][0]:indices[tokenIndex][1]]
		if isShellAssignment(token) {
			continue
		}
		commandWord = tokenIndex
		break
	}

	commandName := ""
	if commandWord >= 0 {
		commandName = path.Base(unquoteShellToken(commandLine[indices[commandWord][0]:indices[commandWord][1]]))
	}
	recognized := isGoTraceCommand(commandName)
	if commandWord < 0 {
		recognized = true // Standalone environment assignments such as WORK=/tmp/...
	}
	if !recognized {
		return line
	}

	subcommandWord := -1
	toolActionWord := -1
	if commandName == "git" || commandName == "go" {
		skipNext := false
		for _, tokenIndex := range words {
			if tokenIndex <= commandWord {
				continue
			}
			token := unquoteShellToken(commandLine[indices[tokenIndex][0]:indices[tokenIndex][1]])
			if skipNext {
				skipNext = false
				continue
			}
			if commandName == "git" && (token == "-c" || token == "-C" || token == "--git-dir" || token == "--work-tree") {
				skipNext = true
				continue
			}
			if isShellAssignment(token) || strings.HasPrefix(token, "-") {
				continue
			}
			if subcommandWord == -1 {
				subcommandWord = tokenIndex
				continue
			}
			if commandName == "go" && unquoteShellToken(commandLine[indices[subcommandWord][0]:indices[subcommandWord][1]]) == "tool" {
				toolActionWord = tokenIndex
			}
			break
		}
	}

	var out strings.Builder
	out.Grow(len(line) + 64)
	out.WriteString(prefix)
	for i, span := range indices {
		token := commandLine[span[0]:span[1]]
		if isWhitespace(token) {
			out.WriteString(token)
			continue
		}
		switch {
		case i == commandWord:
			out.WriteString(sgrBoldGreen(token))
		case i == subcommandWord:
			out.WriteString(sgrBoldCyan(token))
		case i == toolActionWord:
			out.WriteString(sgrBoldYellow(token))
		case isShellAssignment(token):
			out.WriteString(colorizeAssignment(token))
		case isShellOperator(token):
			out.WriteString(sgrBoldMagenta(token))
		case strings.HasPrefix(token, "-"):
			out.WriteString(sgrBoldYellow(token))
		case looksLikePath(unquoteShellToken(token)):
			out.WriteString(sgrBoldBlue(token))
		default:
			out.WriteString(token)
		}
	}
	return out.String()
}

func isGoTraceCommand(name string) bool {
	switch name {
	case "git", "go", "compile", "asm", "link", "buildid",
		"mkdir", "cd", "mv", "rm", "cat", "cp", "ar", "ranlib",
		"gcc", "clang", "env":
		return true
	default:
		return false
	}
}

func isShellAssignment(token string) bool {
	if strings.HasPrefix(token, "-") || token == "" {
		return false
	}
	key, _, ok := strings.Cut(token, "=")
	if !ok || key == "" {
		return false
	}
	for _, r := range key {
		if !(r == '_' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

func colorizeAssignment(token string) string {
	key, value, ok := strings.Cut(token, "=")
	if !ok {
		return sgrBoldYellow(token)
	}
	colored := sgrBoldYellow(key + "=")
	if value != "" && looksLikePath(unquoteShellToken(value)) {
		return colored + sgrBoldBlue(value)
	}
	if value != "" {
		return colored + value
	}
	return colored
}

func isShellOperator(token string) bool {
	switch token {
	case ">", ">>", "<", "<<", "2>", "2>>", ">&", "2>&1", "|", "||", "&&":
		return true
	default:
		return false
	}
}

func looksLikePath(token string) bool {
	return strings.HasPrefix(token, "/") ||
		strings.HasPrefix(token, "./") ||
		strings.HasPrefix(token, "../") ||
		strings.HasPrefix(token, "$WORK") ||
		strings.Contains(token, "/") ||
		strings.HasSuffix(token, ".a") ||
		strings.HasSuffix(token, ".o") ||
		strings.HasSuffix(token, ".go")
}

func unquoteShellToken(token string) string {
	if len(token) >= 2 {
		if (token[0] == '"' && token[len(token)-1] == '"') ||
			(token[0] == '\'' && token[len(token)-1] == '\'') {
			return token[1 : len(token)-1]
		}
	}
	return token
}

func isWhitespace(token string) bool {
	return strings.TrimSpace(token) == ""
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
	case strings.HasPrefix(line, "go: downloading "), strings.HasPrefix(line, "go: finding "):
		return sgrBoldMagenta(line)
	case strings.HasPrefix(line, "go: found "), strings.HasPrefix(line, "go: added "):
		return sgrBoldGreen(line)
	case strings.HasPrefix(line, "go: upgraded "):
		return sgrBoldCyan(line)
	case strings.HasPrefix(line, "go: downgraded "), strings.HasPrefix(line, "go: warning:"):
		return sgrBoldYellow(line)
	case strings.HasPrefix(line, "go: removed "), strings.HasPrefix(line, "go: error:"):
		return sgrBoldRed(line)
	default:
		return line
	}
}

func colorizeStream(in io.Reader, out io.Writer) error {
	return colorizeStreamWith(in, out, colorizeDiagnostic)
}

func colorizeStreamWith(in io.Reader, out io.Writer, colorizeLine func(string) string) error {
	reader := bufio.NewReader(in)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			if _, writeErr := io.WriteString(out, colorizeLine(line)); writeErr != nil {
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
