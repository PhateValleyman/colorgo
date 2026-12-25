# colorgo

`colorgo` wraps the Go command and highlights source locations in diagnostics from `go build`, `go test`, and `go install`. Other Go subcommands are passed through unchanged, including their arguments, input, output streams, and exit status.

## Requirements and installation

Go 1.18 or newer is required. Install the latest published version with:

```sh
go install -trimpath github.com/PhateValleyman/colorgo@latest
```

Make sure Go's install directory (usually `$(go env GOPATH)/bin`) is on your `PATH`.

## Usage

```sh
colorgo build ./...
colorgo test ./...
colorgo test -json ./...
colorgo install ./cmd/...
colorgo env
```

Only source-location diagnostics from `build`, `test`, and `install` are colored; JSON and other output remain intact. Color is enabled only when the affected output stream is a compatible terminal. Set `NO_COLOR=1` to disable colors or `FORCE_COLOR=1` to force ANSI colors.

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
