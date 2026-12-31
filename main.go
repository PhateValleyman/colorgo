package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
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
	colorizeLine := colorizeDiagnostic
	if len(args) >= 2 && args[0] == "mod" && args[1] == "vendor" {
		colorizeLine = colorizeVendorOutputLine
	}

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

func isColorizingCommand(args []string) bool {
	if len(args) == 0 {
		return false
	}

	switch args[0] {
	case "build", "install", "get":
		return true
	case "test":
		// Preserve machine-readable output byte-for-byte.
		for _, arg := range args[1:] {
			if isJSONOutputFlag(arg) {
				return false
			}
		}
		return true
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
