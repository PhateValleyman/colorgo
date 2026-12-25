package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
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
			outputErrors[0] = processOutput(stdout, os.Stdout)
		}()
	}
	if colorStderr {
		readers.Add(1)
		go func() {
			defer readers.Done()
			outputErrors[1] = processOutput(stderr, os.Stderr)
		}()
	}

	// Drain both pipes before Wait closes them, so large child output cannot
	// deadlock and no final unterminated line is lost.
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
	case "build", "test", "install":
		return true
	default:
		return false
	}
}

func colorEnabled(file *os.File) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("CLICOLOR") == "0" {
		return false
	}
	if forceColor(os.Getenv("FORCE_COLOR")) || forceColor(os.Getenv("CLICOLOR_FORCE")) {
		return true
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	if !isTerminal(file) {
		return false
	}
	// Older Windows consoles do not understand ANSI escape sequences. Modern
	// terminals commonly expose one of these compatibility indicators.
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

func isTerminal(file *os.File) bool {
	if file == nil {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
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

func processOutput(in io.Reader, out io.Writer) error {
	if closer, ok := in.(io.Closer); ok {
		defer closer.Close()
	}
	return colorizeStream(in, out)
}
