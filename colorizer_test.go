package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestColorizeDiagnostic(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"line only", "./main.go:12: undefined: missing\n", sgrBoldBlue("./main.go") + ":" + sgrBoldRed("12") + ":" + sgrBoldRed(" undefined: missing") + "\n"},
		{"line and column", "pkg/source.go:12:4: syntax error\n", sgrBoldBlue("pkg/source.go") + ":" + sgrBoldRed("12:4") + ":" + sgrBoldRed(" syntax error") + "\n"},
		{"windows drive path and CRLF", "C:\\work\\source.go:12:4: syntax error\r\n", sgrBoldBlue("C:\\work\\source.go") + ":" + sgrBoldRed("12:4") + ":" + sgrBoldRed(" syntax error") + "\r\n"},
		{"path with spaces", "/work space/source.go:7: message\n", sgrBoldBlue("/work space/source.go") + ":" + sgrBoldRed("7") + ": message\n"},
		{"warning", "main.go:2: warning: deprecated\n", sgrBoldBlue("main.go") + ":" + sgrBoldRed("2") + ":" + sgrBoldYellow(" warning: deprecated") + "\n"},
		{"note", "main.go:2: note: see docs\n", sgrBoldBlue("main.go") + ":" + sgrBoldRed("2") + ":" + sgrBoldCyan(" note: see docs") + "\n"},
		{"plain output", "FAIL\t./pkg [build failed]\n", sgrBoldRed("FAIL\t./pkg [build failed]") + "\n"},
		{"unterminated line", "last output without newline", "last output without newline"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := colorizeDiagnostic(tt.in); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestColorizeGoBuildTrace(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"packagefile equals format", "packagefile github.com/example/pkg=/tmp/cache/pkg.a\n", sgrBoldCyan("packagefile") + " " + sgrBoldGreen("github.com/example/pkg") + "=" + sgrBoldBlue("/tmp/cache/pkg.a") + "\n"},
		{"packagefile without path", "packagefile command-line-arguments\n", sgrBoldCyan("packagefile") + " " + sgrBoldGreen("command-line-arguments") + "\n"},
		{"modinfo", "modinfo \"example build metadata\"\n", sgrBoldMagenta("modinfo") + " \"example build metadata\"\n"},
		{"mkdir", "mkdir -p $WORK/b001/exe/\n", sgrBoldGreen("mkdir") + " " + sgrBoldYellow("-p") + " " + sgrBoldBlue("$WORK/b001/exe/") + "\n"},
		{"working directory", "cd /data/data/com.termux/files/home/project\n", sgrBoldGreen("cd") + " " + sgrBoldBlue("/data/data/com.termux/files/home/project") + "\n"},
		{"linker environment", "GOROOT='' /data/data/com.termux/files/usr/lib/go/pkg/tool/android_arm64/link -o app\n", colorizeAssignment("GOROOT=''") + " " + sgrBoldGreen("/data/data/com.termux/files/usr/lib/go/pkg/tool/android_arm64/link") + " " + sgrBoldYellow("-o") + " app\n"},
		{"git status", "git status --porcelain\n", sgrBoldGreen("git") + " " + sgrBoldCyan("status") + " " + sgrBoldYellow("--porcelain") + "\n"},
		{"git log with flags", "git log --format=%H:%ct -1\n", sgrBoldGreen("git") + " " + sgrBoldCyan("log") + " " + sgrBoldYellow("--format=%H:%ct") + " " + sgrBoldYellow("-1") + "\n"},
		{"git global config option", "git -c log.showSignature=false log --no-decorate -1\n", sgrBoldGreen("git") + " " + sgrBoldYellow("-c") + " log.showSignature=false " + sgrBoldCyan("log") + " " + sgrBoldYellow("--no-decorate") + " " + sgrBoldYellow("-1") + "\n"},
		{"go tool buildid", "go tool buildid ./bin/colorgo\n", sgrBoldGreen("go") + " " + sgrBoldCyan("tool") + " " + sgrBoldYellow("buildid") + " " + sgrBoldBlue("./bin/colorgo") + "\n"},
		{"compiler invocation", "/opt/go/pkg/tool/android_arm64/compile -o $WORK/b001/_pkg_.a ./main.go\n", sgrBoldGreen("/opt/go/pkg/tool/android_arm64/compile") + " " + sgrBoldYellow("-o") + " " + sgrBoldBlue("$WORK/b001/_pkg_.a") + " " + sgrBoldBlue("./main.go") + "\n"},
		{"shell redirection", "cat > /tmp/importcfg.link << 'EOF'\n", sgrBoldGreen("cat") + " " + sgrBoldMagenta(">") + " " + sgrBoldBlue("/tmp/importcfg.link") + " " + sgrBoldMagenta("<<") + " 'EOF'\n"},
		{"elapsed shell trace", "0.010s # cd /tmp/project\n", sgrBoldCyan("0.010s # ") + sgrBoldGreen("cd") + " " + sgrBoldBlue("/tmp/project") + "\n"},
		{"standalone environment", "WORK=/data/local/tmp/go-build\n", sgrBoldYellow("WORK=") + sgrBoldBlue("/data/local/tmp/go-build") + "\n"},
		{"unknown trace preserved", "compile: unknown output\n", "compile: unknown output\n"},
		{"unknown shell command preserved", "python script.py\n", "python script.py\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := colorizeDiagnostic(tt.in); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestColorizeGoTestStatus(t *testing.T) {
	cases := map[string]string{
		"ok\t./pkg\t0.01s":          sgrBoldGreen("ok\t./pkg\t0.01s"),
		"PASS":                      sgrBoldGreen("PASS"),
		"--- PASS: TestRun (0.00s)": sgrBoldGreen("--- PASS: TestRun (0.00s)"),
		"FAIL\t./pkg":               sgrBoldRed("FAIL\t./pkg"),
		"--- FAIL: TestRun (0.00s)": sgrBoldRed("--- FAIL: TestRun (0.00s)"),
		"--- SKIP: TestRun (0.00s)": sgrBoldYellow("--- SKIP: TestRun (0.00s)"),
		"=== RUN   TestRun":         sgrBoldCyan("=== RUN   TestRun"),
	}
	for input, want := range cases {
		if got := colorizeDiagnostic(input); got != want {
			t.Errorf("colorizeDiagnostic(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestColorizeVendorOutputLine(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"module header", "# example.test/dep v1.0.0\n", sgrBoldMagenta("# example.test/dep v1.0.0") + "\n"},
		{"replacement header", "# example.test/dep => ../dep\n", sgrBoldMagenta("# example.test/dep => ../dep") + "\n"},
		{"module metadata", "## explicit; go 1.19.3\n", sgrBoldCyan("## explicit; go 1.19.3") + "\n"},
		{"package path and CRLF", "example.test/dep\r\n", sgrBoldBlue("example.test/dep") + "\r\n"},
		{"unrelated output", "vendor complete\n", "vendor complete\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := colorizeVendorOutputLine(tt.in); got != tt.want {
				t.Fatalf("colorizeVendorOutputLine(%q) = %q, want %q", tt.in, got, tt.want)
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
		t.Fatalf("changed output: got %d bytes, want %d", len(got), len(input))
	}
}

func TestColorEnabledEnvironmentPrecedence(t *testing.T) {
	file, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	t.Setenv("NO_COLOR", "1")
	t.Setenv("CLICOLOR", "")
	t.Setenv("FORCE_COLOR", "1")
	t.Setenv("CLICOLOR_FORCE", "")
	if colorEnabled(file) {
		t.Fatal("NO_COLOR must disable forced color")
	}

	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR", "0")
	if colorEnabled(file) {
		t.Fatal("CLICOLOR=0 must disable forced color")
	}

	t.Setenv("CLICOLOR", "")
	if !colorEnabled(file) {
		t.Fatal("FORCE_COLOR=1 must enable color for redirected output")
	}
}

func TestColorizeBuildPackageList(t *testing.T) {
	for _, line := range []string{
		"fmt\n",
		"net/http\n",
		"example.test/app/cmd/hello\n",
		"command-line-arguments\n",
	} {
		if got, want := colorizeBuildLine(line), sgrBoldBlue(strings.TrimSuffix(line, "\n"))+"\n"; got != want {
			t.Errorf("colorizeBuildLine(%q) = %q, want %q", line, got, want)
		}
	}
	// Diagnostics still go through the diagnostic colorizer.
	in := "./main.go:3: undefined: missing\n"
	if got := colorizeBuildLine(in); got != colorizeDiagnostic(in) {
		t.Errorf("colorizeBuildLine(%q) = %q, want diagnostic coloring", in, got)
	}
}

func TestColorizeTidyDiff(t *testing.T) {
	tests := []struct{ in, want string }{
		{"diff current/go.mod tidy/go.mod\n", sgrBoldMagenta("diff current/go.mod tidy/go.mod") + "\n"},
		{"--- current/go.mod\n", sgrBoldRed("--- current/go.mod") + "\n"},
		{"+++ tidy/go.mod\n", sgrBoldGreen("+++ tidy/go.mod") + "\n"},
		{"@@ -1,3 +1,5 @@\n", sgrBoldCyan("@@ -1,3 +1,5 @@") + "\n"},
		{"+require example.test/dep v1.0.0\n", sgrBoldGreen("+require example.test/dep v1.0.0") + "\n"},
		{"-require example.test/dep v0.9.0\n", sgrBoldRed("-require example.test/dep v0.9.0") + "\n"},
		{" go 1.21\n", " go 1.21\n"},
		{" module example.test/app\n", " module example.test/app\n"},
	}
	for _, tt := range tests {
		if got := colorizeTidyLine(tt.in); got != tt.want {
			t.Errorf("colorizeTidyLine(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestColorizeTestAndModuleExtras(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"indented subtest pass", "    --- PASS: TestSub/child (0.00s)\n", "    " + sgrBoldGreen("--- PASS: TestSub/child (0.00s)") + "\n"},
		{"indented subtest fail", "    --- FAIL: TestSub/bad (0.00s)\n", "    " + sgrBoldRed("--- FAIL: TestSub/bad (0.00s)") + "\n"},
		{"indented diagnostic", "    app_test.go:12: not today\n", "    " + sgrBoldBlue("app_test.go") + ":" + sgrBoldRed("12") + ": not today\n"},
		{"panic", "panic: boom [recovered, repanicked]\n", sgrBoldRed("panic: boom [recovered, repanicked]") + "\n"},
		{"goroutine", "goroutine 21 [running]:\n", sgrBoldYellow("goroutine 21 [running]:") + "\n"},
		{"stack frame", "\t/home/user/app/main.go:9 +0x25\n", "\t" + sgrBoldBlue("/home/user/app/main.go") + ":" + sgrBoldRed("9") + " +0x25\n"},
		{"coverage full", "coverage: 100.0% of statements\n", sgrBoldCyan("coverage: ") + sgrBoldGreen("100.0%") + " of statements\n"},
		{"coverage zero", "\texample.test/app/cmd/hello\t\tcoverage: 0.0% of statements\n", "\t" + sgrBoldCyan("example.test/app/cmd/hello\t\tcoverage: ") + sgrBoldYellow("0.0%") + " of statements\n"},
		{"exit status", "exit status 1\n", sgrBoldRed("exit status 1") + "\n"},
		{"benchmark", "BenchmarkMessage-8   \t1000\t 123 ns/op\n", sgrBoldCyan("BenchmarkMessage-8") + "   \t1000\t 123 ns/op\n"},
		{"bench header", "goos: linux\n", sgrBoldCyan("goos:") + " linux\n"},
		{"package header", "# example.test/app\n", sgrBoldCyan("# example.test/app") + "\n"},
		{"vet header", "# [example.test/app]\n", sgrBoldCyan("# [example.test/app]") + "\n"},
		{"module fetch ok", "# get https://proxy.golang.org/example.test/dep/@v/v1.0.0.info: 200 OK (0.681s)\n", sgrBoldCyan("# get") + " " + sgrBoldBlue("https://proxy.golang.org/example.test/dep/@v/v1.0.0.info") + ": " + sgrBoldGreen("200 OK (0.681s)") + "\n"},
		{"module fetch missing", "# get https://proxy.golang.org/example.test/@v/v1.0.0.info: 404 Not Found (0.777s)\n", sgrBoldCyan("# get") + " " + sgrBoldBlue("https://proxy.golang.org/example.test/@v/v1.0.0.info") + ": " + sgrBoldYellow("404 Not Found (0.777s)") + "\n"},
		{"module lock", "# lock /tmp/cache/vcs/abc.lock\n", sgrBoldCyan("# lock") + " " + sgrBoldBlue("/tmp/cache/vcs/abc.lock") + "\n"},
		{"module error", "go: example.test/missing@latest: unrecognized import path\n", sgrBoldRed("go: example.test/missing@latest: unrecognized import path") + "\n"},
		{"module info", "go: no dependencies to vendor\n", sgrBoldCyan("go: no dependencies to vendor") + "\n"},
		{"tidy unused", "unused github.com/pkg/errors\n", sgrBoldYellow("unused github.com/pkg/errors") + "\n"},
		{"module error continuation", "\texample.test/missing/pkg: cannot find module providing package example.test/missing/pkg\n", "\t" + sgrBoldBlue("example.test/missing/pkg") + ": " + sgrBoldRed("cannot find module providing package example.test/missing/pkg") + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := colorizeDiagnostic(tt.in); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestColorizeCompoundShellTrace(t *testing.T) {
	in := "cd /tmp/cache/vcs/abc; git ls-remote -q https://github.com/pkg/errors\n"
	want := sgrBoldGreen("cd") + " " + sgrBoldBlue("/tmp/cache/vcs/abc") + sgrBoldMagenta(";") +
		" " + sgrBoldGreen("git") + " " + sgrBoldCyan("ls-remote") + " " + sgrBoldYellow("-q") +
		" " + sgrBoldBlue("https://github.com/pkg/errors") + "\n"
	if got := colorizeDiagnostic(in); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestColorizeLeavesNonTraceGoAndGitLines(t *testing.T) {
	for _, line := range []string{
		"go 1.21\n",
		"git is great\n",
		"module example.test/app\n",
	} {
		if got := colorizeDiagnostic(line); got != line {
			t.Errorf("colorizeDiagnostic(%q) = %q, want unchanged", line, got)
		}
	}
}
