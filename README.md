# colorgo

`colorgo` wraps the Go command and highlights compiler diagnostics, Go build trace output, module-operation messages, and test results. It supports `go build`, `go test`, `go install`, `go get`, `go mod tidy`, and `go mod vendor`; all other Go subcommands are passed through unchanged, including arguments, stdin, output streams, and exit status.

## Requirements and installation

Go 1.19.3 or newer is required. Install the latest version with:

```sh
go install github.com/PhateValleyman/colorgo@latest
```

Make sure Go's install directory (usually `$(go env GOPATH)/bin`) is on your `PATH`.

## Usage

```sh
colorgo build ./...
colorgo build -v -x ./...
colorgo test ./...
colorgo test -json ./...
colorgo install ./cmd/...
colorgo get example.com/module@latest
colorgo mod tidy
colorgo mod vendor
colorgo env
```

Interactive output uses bold blue source paths and filesystem paths, red line/column locations and errors, yellow warnings and skipped tests, cyan build metadata, green build commands and successful test results, and magenta module metadata. Module download, add, upgrade, downgrade, and removal messages are highlighted when Go emits them; verbose `go mod vendor -v` output colors module headers, metadata, and package paths. Verbose Go build traces also highlight recognized shell commands and their arguments: Git operations, `go tool` subcommands, compiler/assembler/linker/build-ID tools, filesystem commands, environment assignments, options, paths, and shell redirections. Original spacing and quoting are preserved, and unknown commands or output are passed through unchanged. `go test -json` is passed through without color changes for every Go-supported true boolean spelling so its output remains machine-readable.

Color is detected independently for stdout and stderr and is enabled only for terminal streams. On Linux and Android, terminal detection uses `TIOCGWINSZ`, so character devices such as `/dev/null` are not mistaken for terminals. Set `NO_COLOR=1` to disable colors, `FORCE_COLOR=1` to force ANSI output (including redirected output), or `CLICOLOR=0` to disable colors. `NO_COLOR` and `CLICOLOR=0` take precedence over force-color variables. `TERM=dumb` disables automatic color detection.

The wrapper returns the underlying `go` command's exit status, so failed builds and tests remain failures in scripts and CI.

## Build targets

```sh
make test
make native
make redmi   # Android ARM64
make server  # Linux ARMv5
```

The cross-build targets use Go's pure-Go toolchain and do not require an external C cross-compiler. Build outputs are written under `./bin/`.

## Optional shell aliases

Bash (`~/.bashrc`):

```sh
alias go=colorgo
```

Fish (`~/.config/fish/config.fish`):

```fish
alias go colorgo
```

## License

[BSD 3-Clause License](http://opensource.org/licenses/BSD-3-Clause)
