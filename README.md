# colorgo
`colorgo` is a wrapper to `go` command that colorizes output from `go build` and `go install`.

# Installation
```
go get -u github.com/PhateValleyman/colorgo
```

# Usage
```bash
colorgo build
```

# alias
`colorgo` changes nothing to sub-commands other than `go build` and  `go install`. So you can optionally define alias in your shell conf so that `go build` and  `go install` always prints colorized error message:

bash: `~/.bashrc`
```
alias go=colorgo
```

fish-shell: `~/.config/fish/config.fish`
```
alias go colorgo
```

