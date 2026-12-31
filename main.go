package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	cmd := exec.Command("go", args...)
	cmd.Stdin = os.Stdin

	if !isColorizingCommand(args) {
		return runDirect(cmd)
	}

	colorStdout := colorEnabled(os.Stdout)
	colorStderr := colorEnabled(os.Stderr)
	if !colorStdout && !colorStderr {
		return runDirect(cmd)
	}
	colorizeLine := colorizerForCommand(args)

	var stdout, stderr io.ReadCloser
	var err error
	if colorStdout {
		stdout, err = cmd.StdoutPipe()
		if err != nil {
			fmt.Fprintf(os.Stderr, "colorgo: cannot capture go stdout: %v\n", err)
			return 1
		}
	} else {
		cmd.Stdout = os.Stdout
	}
	if colorStderr {
		stderr, err = cmd.StderrPipe()
		if err != nil {
			fmt.Fprintf(os.Stderr, "colorgo: cannot capture go stderr: %v\n", err)
			return 1
		}
	} else {
		cmd.Stderr = os.Stderr
	}

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "colorgo: cannot run go: %v\n", err)
		return 127
	}
	stopForwarding := forwardSignals(cmd.Process)
	defer stopForwarding()

	var readers sync.WaitGroup
	var outputErrors [2]error
	if colorStdout {
		readers.Add(1)
		go func() {
			defer readers.Done()
			outputErrors[0] = processOutput(stdout, os.Stdout, colorizeLine)
		}()
	}
	if colorStderr {
		readers.Add(1)
		go func() {
			defer readers.Done()
			outputErrors[1] = processOutput(stderr, os.Stderr, colorizeLine)
		}()
	}

	// Drain both pipes before Wait to avoid deadlocks on large child output.
	readers.Wait()
	waitErr := cmd.Wait()
	for _, outputErr := range outputErrors {
		if outputErr != nil {
			fmt.Fprintf(os.Stderr, "colorgo: writing go output: %v\n", outputErr)
			return 1
		}
	}
	if waitErr != nil {
		return commandExitCode(waitErr)
	}
	return 0
}

func runDirect(cmd *exec.Cmd) int {
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return commandExitCode(err)
	}
	return 0
}

// forwardSignals passes interrupt and termination signals to the go child so
// it is not left running when colorgo itself is stopped from a script. In a
// terminal both processes already share a process group, in which case the
// extra signal is harmless. The returned function stops forwarding.
func forwardSignals(process *os.Process) func() {
	if process == nil {
		return func() {}
	}
	signals := make(chan os.Signal, 2)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case sig := <-signals:
				_ = process.Signal(sig)
			case <-done:
				return
			}
		}
	}()
	return func() {
		signal.Stop(signals)
		close(done)
	}
}

// commandArgs strips the global -C flag that may precede the subcommand,
// as in "go -C dir build ./...", so the subcommand can be recognized.
func commandArgs(args []string) []string {
	if len(args) >= 2 && args[0] == "-C" {
		return args[2:]
	}
	if len(args) >= 1 && strings.HasPrefix(args[0], "-C=") {
		return args[1:]
	}
	return args
}

func isColorizingCommand(args []string) bool {
	args = commandArgs(args)
	if len(args) == 0 {
		return false
	}

	switch args[0] {
	case "build", "install", "get", "test":
		// Preserve machine-readable JSON output byte-for-byte. The build,
		// install, and get commands accept the same -json build flag as
		// test, so it must disable coloring for all of them.
		return !hasJSONOutputFlag(args[1:])
	case "mod":
		if len(args) < 2 {
			return false
		}
		switch args[1] {
		case "tidy", "vendor":
			return true
		default:
			return false
		}
	default:
		return false
	}
}

// colorizerForCommand picks the line colorizer that matches the output the
// selected go subcommand produces.
func colorizerForCommand(args []string) func(string) string {
	args = commandArgs(args)
	if len(args) == 0 {
		return colorizeDiagnostic
	}
	switch args[0] {
	case "build", "install":
		// Verbose builds print one package import path per line.
		return colorizeBuildLine
	case "mod":
		if len(args) >= 2 {
			switch args[1] {
			case "vendor":
				return colorizeVendorOutputLine
			case "tidy":
				return colorizeTidyLine
			}
		}
	}
	return colorizeDiagnostic
}

// valueFlags are go flags that take their value as the following argument,
// so a following "-json" is that value rather than the JSON output flag.
var valueFlags = map[string]bool{
	"-asmflags": true, "-benchtime": true, "-buildvcs": true,
	"-C": true, "-compiler": true, "-count": true, "-covermode": true,
	"-coverpkg": true, "-coverprofile": true, "-cpu": true,
	"-exec": true, "-fuzz": true, "-fuzzminimizetime": true,
	"-fuzztime": true, "-gccgoflags": true, "-gcflags": true,
	"-installsuffix": true, "-ldflags": true, "-list": true,
	"-mod": true, "-modfile": true, "-o": true, "-overlay": true,
	"-p": true, "-parallel": true, "-pkgdir": true, "-run": true,
	"-bench": true, "-shuffle": true, "-skip": true, "-tags": true,
	"-timeout": true, "-toolexec": true, "-workfile": true,
}

func hasJSONOutputFlag(args []string) bool {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			// Everything after -- is a package or program argument.
			return false
		}
		if isJSONOutputFlag(arg) {
			return true
		}
		if valueFlags[arg] && i+1 < len(args) {
			i++ // Skip the flag value.
		}
	}
	return false
}

func isJSONOutputFlag(arg string) bool {
	if arg == "-json" || arg == "--json" {
		return true
	}
	name, value, hasValue := strings.Cut(arg, "=")
	if !hasValue || (name != "-json" && name != "--json") {
		return false
	}
	enabled, err := strconv.ParseBool(value)
	return err == nil && enabled
}

func colorEnabled(file *os.File) bool {
	// NO_COLOR takes precedence over force-color variables.
	if os.Getenv("NO_COLOR") != "" || os.Getenv("CLICOLOR") == "0" {
		return false
	}
	if forceColor(os.Getenv("FORCE_COLOR")) || forceColor(os.Getenv("CLICOLOR_FORCE")) {
		return true
	}
	if os.Getenv("TERM") == "dumb" || !isTerminal(file) {
		return false
	}
	if os.PathSeparator == '\\' && os.Getenv("WT_SESSION") == "" &&
		os.Getenv("ANSICON") == "" && os.Getenv("ConEmuANSI") != "ON" &&
		os.Getenv("TERM") == "" {
		return false
	}
	return true
}

func forceColor(value string) bool {
	return value != "" && value != "0"
}

func commandExitCode(err error) int {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if code, ok := signalExitCode(exitErr.ProcessState); ok {
			return code
		}
		if code := exitErr.ExitCode(); code >= 0 {
			return code
		}
		return 1
	}
	fmt.Fprintf(os.Stderr, "colorgo: %v\n", err)
	return 127
}

func processOutput(in io.Reader, out io.Writer, colorizeLine func(string) string) error {
	if closer, ok := in.(io.Closer); ok {
		defer closer.Close()
	}
	return colorizeStreamWith(in, out, colorizeLine)
}
