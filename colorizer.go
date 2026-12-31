package main

import (
	"bytes"
	"io"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Match Go source diagnostics with optional column numbers and Windows drive paths.
var buildRE = regexp.MustCompile(`^([ \t]*)(.+?\.(?:go|s|S|c|h|cc|cpp|cxx)):([0-9]+)(?::([0-9]+))?:(.*)$`)

// Match a panic stack frame such as "\t/path/to/file.go:123 +0x1a2".
var stackFrameRE = regexp.MustCompile(`^([ \t]*)(.+?\.go):([0-9]+)([ \t]+\+0x[0-9a-fA-F]+.*)$`)

var shellTokenRE = regexp.MustCompile(`\s+|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|[^\s]+`)
var elapsedPrefixRE = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?s)( # )`)
var goroutineRE = regexp.MustCompile(`^goroutine [0-9]+ \[.*\]:$`)
var benchmarkRE = regexp.MustCompile(`^(Benchmark\S+)(\s+[0-9]+\s+.*)$`)
var coverageRE = regexp.MustCompile(`^(.*coverage: )([0-9]+(?:\.[0-9]+)?%)(.*)$`)
var importPathRE = regexp.MustCompile(`^[a-z0-9][a-z0-9_.\-/]*$`)

func colorizeDiagnostic(line string) string {
	body, ending := splitLineEnding(line)
	if matches := buildRE.FindStringSubmatch(body); matches != nil {
		location := matches[3]
		if matches[4] != "" {
			location += ":" + matches[4]
		}
		message := matches[5]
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
		return matches[1] + sgrBoldBlue(matches[2]) + ":" + sgrBoldRed(location) + ":" + message + ending
	}
	if matches := stackFrameRE.FindStringSubmatch(body); matches != nil {
		return matches[1] + sgrBoldBlue(matches[2]) + ":" + sgrBoldRed(matches[3]) + matches[4] + ending
	}
	return colorizeGoBuildLine(colorizeStatus(body)) + ending
}

// colorizeBuildLine additionally highlights the package import paths that
// "go build -v" and "go install -v" print one per line.
func colorizeBuildLine(line string) string {
	body, ending := splitLineEnding(line)
	if isImportPathLine(body) {
		return sgrBoldBlue(body) + ending
	}
	return colorizeDiagnostic(line)
}

// isImportPathLine reports whether a whole line is a single package import
// path such as "fmt", "net/http", or "example.test/app/cmd/hello".
func isImportPathLine(body string) bool {
	if !importPathRE.MatchString(body) {
		return false
	}
	// Source and archive file names are not package paths.
	for _, suffix := range []string{".go", ".s", ".a", ".o"} {
		if strings.HasSuffix(body, suffix) {
			return false
		}
	}
	return true
}

// colorizeTidyLine additionally highlights the unified diff printed by
// "go mod tidy -diff" without touching its context lines.
func colorizeTidyLine(line string) string {
	body, ending := splitLineEnding(line)
	switch {
	case strings.HasPrefix(body, "diff "):
		return sgrBoldMagenta(body) + ending
	case strings.HasPrefix(body, "--- "):
		return sgrBoldRed(body) + ending
	case strings.HasPrefix(body, "+++ "):
		return sgrBoldGreen(body) + ending
	case strings.HasPrefix(body, "@@ "):
		return sgrBoldCyan(body) + ending
	case strings.HasPrefix(body, "+"):
		return sgrBoldGreen(body) + ending
	case strings.HasPrefix(body, "-"):
		return sgrBoldRed(body) + ending
	default:
		return colorizeDiagnostic(line)
	}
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
// changing spacing, quoting, arguments, or unrecognized output. Compound
// commands such as "cd /path; git ls-remote -q URL" highlight every command.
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
	tokenAt := func(tokenIndex int) string {
		return commandLine[indices[tokenIndex][0]:indices[tokenIndex][1]]
	}

	commandWords := map[int]bool{}
	subcommandWords := map[int]bool{}
	toolActionWords := map[int]bool{}

	expectCommand := true
	leadingCommand := true
	currentCommand := ""
	subcommand := ""
	skipNext := false
	for _, tokenIndex := range words {
		token := tokenAt(tokenIndex)
		plain := unquoteShellToken(strings.TrimSuffix(token, ";"))

		if isShellOperator(token) || token == ";" {
			expectCommand = true
			leadingCommand = false
			currentCommand = ""
			subcommand = ""
			continue
		}
		if expectCommand {
			if isShellAssignment(token) {
				continue
			}
			name := path.Base(plain)
			if !isGoTraceCommand(name) {
				if leadingCommand {
					// An unrecognized leading command means this is not a
					// Go trace line at all; leave it exactly as printed.
					return line
				}
				expectCommand = false
				currentCommand = ""
				continue
			}
			commandWords[tokenIndex] = true
			currentCommand = name
			subcommand = ""
			expectCommand = false
			leadingCommand = false
			if strings.HasSuffix(token, ";") {
				expectCommand = true
				currentCommand = ""
			}
			continue
		}

		// Arguments of the current command. Only git and go take a
		// subcommand word worth highlighting.
		if (currentCommand == "git" || currentCommand == "go") && subcommand == "" {
			if skipNext {
				skipNext = false
			} else if isCommandOptionWithValue(currentCommand, plain) {
				skipNext = true
			} else if isShellAssignment(plain) || strings.HasPrefix(plain, "-") {
				// Global option or assignment before the subcommand.
			} else if isKnownSubcommand(currentCommand, plain) {
				subcommand = plain
				subcommandWords[tokenIndex] = true
			} else if len(commandWords) == 1 && len(subcommandWords) == 0 {
				// "go 1.21" in a diff or "git is great" in test output is
				// not a trace command; leave the line unchanged.
				return line
			} else {
				subcommand = plain
			}
		} else if currentCommand == "go" && subcommand == "tool" &&
			len(toolActionWords) == 0 && !strings.HasPrefix(plain, "-") {
			toolActionWords[tokenIndex] = true
		}

		if strings.HasSuffix(token, ";") && len(token) > 1 {
			expectCommand = true
			leadingCommand = false
			currentCommand = ""
			subcommand = ""
		}
	}
	if len(commandWords) == 0 {
		// Standalone environment assignments such as WORK=/tmp/... are
		// still highlighted; anything else stays unchanged.
		for _, tokenIndex := range words {
			if !isShellAssignment(tokenAt(tokenIndex)) {
				return line
			}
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
		core, semicolon := token, ""
		if strings.HasSuffix(token, ";") && len(token) > 1 && !commandWords[i] {
			core, semicolon = strings.TrimSuffix(token, ";"), ";"
		}
		switch {
		case commandWords[i]:
			out.WriteString(sgrBoldGreen(token))
		case subcommandWords[i]:
			out.WriteString(sgrBoldCyan(core))
		case toolActionWords[i]:
			out.WriteString(sgrBoldYellow(core))
		case isShellAssignment(core):
			out.WriteString(colorizeAssignment(core))
		case isShellOperator(core):
			out.WriteString(sgrBoldMagenta(core))
		case strings.HasPrefix(core, "-"):
			out.WriteString(sgrBoldYellow(core))
		case looksLikePath(unquoteShellToken(core)):
			out.WriteString(sgrBoldBlue(core))
		default:
			out.WriteString(core)
		}
		if semicolon != "" {
			out.WriteString(sgrBoldMagenta(semicolon))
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

// isCommandOptionWithValue reports whether a git or go global option takes
// its value as the following argument, before the subcommand word.
func isCommandOptionWithValue(command, token string) bool {
	if command == "git" {
		switch token {
		case "-c", "-C", "--git-dir", "--work-tree", "--namespace",
			"--exec-path", "--config-env", "--super-prefix":
			return true
		}
	}
	if command == "go" && token == "-C" {
		return true
	}
	return false
}

func isKnownSubcommand(command, token string) bool {
	if command == "go" {
		switch token {
		case "bug", "build", "clean", "doc", "env", "fix", "fmt",
			"generate", "get", "help", "install", "list", "mod", "run",
			"telemetry", "test", "tool", "version", "vet", "work":
			return true
		}
		return false
	}
	// git subcommands that Go's module downloads and build stamping run.
	switch token {
	case "add", "am", "apply", "archive", "bisect", "blame", "branch",
		"bundle", "cat-file", "check-ignore", "checkout", "checkout-index",
		"cherry-pick", "clean", "clone", "commit", "commit-tree", "config",
		"credential", "describe", "diff", "diff-files", "diff-index",
		"diff-tree", "fast-import", "fetch", "for-each-ref", "format-patch",
		"fsck", "gc", "grep", "hash-object", "index-pack", "init", "log",
		"ls-files", "ls-remote", "ls-tree", "merge", "merge-base", "mv",
		"notes", "pack-objects", "prune", "pull", "push", "read-tree",
		"rebase", "reflog", "remote", "replace", "reset", "restore",
		"rev-list", "rev-parse", "rm", "send-email", "shortlog", "show",
		"show-ref", "sparse-checkout", "stash", "status", "submodule",
		"switch", "symbolic-ref", "tag", "update-index", "update-ref",
		"verify-pack", "version", "worktree":
		return true
	}
	return false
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

// colorizeStatus highlights whole-line status output from go test and the
// module commands. Indentation is preserved outside the color, so indented
// subtest results are highlighted like top-level ones.
func colorizeStatus(line string) string {
	indent, body := splitIndent(line)
	if colored, ok := colorizeStatusBody(body); ok {
		return indent + colored
	}
	return line
}

func splitIndent(line string) (string, string) {
	trimmed := strings.TrimLeft(line, " \t")
	return line[:len(line)-len(trimmed)], trimmed
}

func colorizeStatusBody(line string) (string, bool) {
	switch {
	case strings.HasPrefix(line, "ok\t"), strings.HasPrefix(line, "ok "),
		line == "PASS", strings.HasPrefix(line, "PASS\t"),
		strings.HasPrefix(line, "--- PASS:"):
		return sgrBoldGreen(line), true
	case line == "FAIL", strings.HasPrefix(line, "FAIL\t"),
		strings.HasPrefix(line, "FAIL "), strings.HasPrefix(line, "--- FAIL:"),
		strings.HasPrefix(line, "panic:"), strings.HasPrefix(line, "panic("),
		strings.HasPrefix(line, "fatal error:"):
		return sgrBoldRed(line), true
	case strings.HasPrefix(line, "?\t"), strings.HasPrefix(line, "? "),
		strings.HasPrefix(line, "=== RUN "), strings.HasPrefix(line, "=== PAUSE "),
		strings.HasPrefix(line, "=== CONT "), strings.HasPrefix(line, "=== NAME "):
		return sgrBoldCyan(line), true
	case strings.HasPrefix(line, "--- SKIP:"):
		return sgrBoldYellow(line), true
	case goroutineRE.MatchString(line):
		return sgrBoldYellow(line), true
	case strings.HasPrefix(line, "exit status "):
		if strings.TrimSpace(strings.TrimPrefix(line, "exit status ")) == "0" {
			return sgrBoldGreen(line), true
		}
		return sgrBoldRed(line), true
	case strings.HasPrefix(line, "testing: warning:"):
		return sgrBoldYellow(line), true
	case strings.HasPrefix(line, "goos: "), strings.HasPrefix(line, "goarch: "),
		strings.HasPrefix(line, "pkg: "), strings.HasPrefix(line, "cpu: "):
		key, value, _ := strings.Cut(line, ": ")
		return sgrBoldCyan(key+":") + " " + value, true
	case strings.HasPrefix(line, "unused "):
		// "go mod tidy -v" reports each removed module this way.
		return sgrBoldYellow(line), true
	case strings.HasPrefix(line, "# get "):
		return colorizeModuleFetch(line), true
	case strings.HasPrefix(line, "# lock "):
		return sgrBoldCyan("# lock") + " " + sgrBoldBlue(strings.TrimPrefix(line, "# lock ")), true
	case line == "# import config":
		return sgrBoldCyan(line), true
	case isPackageHeader(line):
		// "# example.test/app" and the vet form "# [example.test/app]".
		return sgrBoldCyan(line), true
	}

	if matches := benchmarkRE.FindStringSubmatch(line); matches != nil {
		return sgrBoldCyan(matches[1]) + matches[2], true
	}
	if matches := coverageRE.FindStringSubmatch(line); matches != nil {
		percent := matches[2]
		colored := sgrBoldCyan(percent)
		if value, err := strconv.ParseFloat(strings.TrimSuffix(percent, "%"), 64); err == nil {
			switch {
			case value == 0:
				colored = sgrBoldYellow(percent)
			case value >= 100:
				colored = sgrBoldGreen(percent)
			}
		}
		return sgrBoldCyan(matches[1]) + colored + matches[3], true
	}
	if colored, ok := colorizeModuleMessage(line); ok {
		return colored, true
	}
	if colored, ok := colorizeModuleErrorContinuation(line); ok {
		return colored, true
	}
	return line, false
}

// isPackageHeader reports whether a line is the "# package" header that the
// go command prints before compiler and vet diagnostics for a package.
func isPackageHeader(line string) bool {
	if !strings.HasPrefix(line, "# ") {
		return false
	}
	rest := strings.TrimPrefix(line, "# ")
	if strings.HasPrefix(rest, "[") && strings.HasSuffix(rest, "]") {
		rest = rest[1 : len(rest)-1]
	}
	return rest != "" && !strings.ContainsAny(rest, " \t")
}

// colorizeModuleFetch highlights the "# get URL[: status (elapsed)]" lines
// that "go get -x" and "go mod tidy -x" print for module proxy requests.
func colorizeModuleFetch(line string) string {
	rest := strings.TrimPrefix(line, "# get ")
	url, status, hasStatus := rest, "", false
	if index := strings.Index(rest, ": "); index > 0 {
		if tail := rest[index+2:]; len(tail) > 0 && tail[0] >= '0' && tail[0] <= '9' {
			url, status, hasStatus = rest[:index], tail, true
		}
	}
	colored := sgrBoldCyan("# get") + " " + sgrBoldBlue(url)
	if hasStatus {
		switch {
		case strings.HasPrefix(status, "200"):
			colored += ": " + sgrBoldGreen(status)
		case strings.HasPrefix(status, "404"), strings.HasPrefix(status, "410"):
			colored += ": " + sgrBoldYellow(status)
		default:
			colored += ": " + sgrBoldRed(status)
		}
	}
	return colored
}

// colorizeModuleMessage highlights the "go: ..." progress and error lines
// from go get, go install, go mod tidy, and go mod vendor.
func colorizeModuleMessage(line string) (string, bool) {
	if !strings.HasPrefix(line, "go: ") {
		return line, false
	}
	switch {
	case strings.HasPrefix(line, "go: downloading "), strings.HasPrefix(line, "go: finding "):
		return sgrBoldMagenta(line), true
	case strings.HasPrefix(line, "go: found "), strings.HasPrefix(line, "go: added "):
		return sgrBoldGreen(line), true
	case strings.HasPrefix(line, "go: upgraded "):
		return sgrBoldCyan(line), true
	case strings.HasPrefix(line, "go: downgraded "), strings.HasPrefix(line, "go: warning:"):
		return sgrBoldYellow(line), true
	case strings.HasPrefix(line, "go: no "):
		// Informational, e.g. "go: no dependencies to vendor".
		return sgrBoldCyan(line), true
	default:
		// Remaining "go: ..." lines are errors, e.g. an unrecognized
		// import path or a module that cannot be found.
		return sgrBoldRed(line), true
	}
}

// colorizeModuleErrorContinuation highlights the indented package line that
// follows a module error, e.g. "\texample.test/pkg: cannot find module ...".
func colorizeModuleErrorContinuation(line string) (string, bool) {
	target, message, ok := strings.Cut(line, ": ")
	if !ok || strings.ContainsAny(target, " \t") {
		return line, false
	}
	if !strings.Contains(target, "/") && !strings.Contains(target, ".") {
		return line, false
	}
	for _, phrase := range []string{
		"cannot find", "no required module", "missing",
		"does not contain", "is not in", "no matching versions",
	} {
		if strings.Contains(message, phrase) {
			return sgrBoldBlue(target) + ": " + sgrBoldRed(message), true
		}
	}
	return line, false
}

func colorizeStream(in io.Reader, out io.Writer) error {
	return colorizeStreamWith(in, out, colorizeDiagnostic)
}

// partialLineFlushDelay bounds how long output without a trailing newline
// (a test prompt, a progress line) may sit in the buffer before it is
// written through unchanged, so interactive output is not held back.
const partialLineFlushDelay = 50 * time.Millisecond

func colorizeStreamWith(in io.Reader, out io.Writer, colorizeLine func(string) string) error {
	type chunk struct {
		data []byte
		err  error
	}
	chunks := make(chan chunk, 16)
	done := make(chan struct{})
	defer close(done)
	go func() {
		buffer := make([]byte, 32*1024)
		for {
			n, err := in.Read(buffer)
			if n > 0 {
				data := make([]byte, n)
				copy(data, buffer[:n])
				select {
				case chunks <- chunk{data: data}:
				case <-done:
					return
				}
			}
			if err != nil {
				select {
				case chunks <- chunk{err: err}:
				case <-done:
				}
				return
			}
		}
	}()

	var pending []byte
	flushedPartial := false
	timer := time.NewTimer(partialLineFlushDelay)
	if !timer.Stop() {
		<-timer.C
	}
	defer timer.Stop()
	armTimer := func() {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(partialLineFlushDelay)
	}
	write := func(data string) error {
		_, err := io.WriteString(out, data)
		return err
	}

	for {
		select {
		case received := <-chunks:
			if len(received.data) > 0 {
				pending = append(pending, received.data...)
				for {
					index := bytes.IndexByte(pending, '\n')
					if index < 0 {
						break
					}
					line := string(pending[:index+1])
					pending = pending[index+1:]
					if flushedPartial {
						// The start of this line already went out
						// unchanged; keep the rest unchanged too.
						if err := write(line); err != nil {
							return err
						}
						flushedPartial = false
					} else if err := write(colorizeLine(line)); err != nil {
						return err
					}
				}
				if len(pending) > 0 && !flushedPartial {
					armTimer()
				}
			}
			if received.err != nil {
				if len(pending) > 0 {
					line := string(pending)
					if flushedPartial {
						if err := write(line); err != nil {
							return err
						}
					} else if err := write(colorizeLine(line)); err != nil {
						return err
					}
				}
				if received.err == io.EOF {
					return nil
				}
				return received.err
			}
		case <-timer.C:
			if len(pending) > 0 && !flushedPartial {
				if err := write(string(pending)); err != nil {
					return err
				}
				pending = pending[:0]
				flushedPartial = true
			}
		}
	}
}
