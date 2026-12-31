package main

import "testing"

func TestIsColorizingCommand(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{name: "build", args: []string{"build", "./..."}, want: true},
		{name: "build with trace flags", args: []string{"build", "-v", "-x", "./..."}, want: true},
		{name: "test", args: []string{"test", "./..."}, want: true},
		{name: "test with verbose flags", args: []string{"test", "-v", "./..."}, want: true},
		{name: "test JSON", args: []string{"test", "-json", "./..."}, want: false},
		{name: "test JSON explicit", args: []string{"test", "-json=true", "./..."}, want: false},
		{name: "test JSON mixed case", args: []string{"test", "-json=TRUE", "./..."}, want: false},
		{name: "test JSON short boolean", args: []string{"test", "-json=t", "./..."}, want: false},
		{name: "test JSON numeric true", args: []string{"test", "-json=1", "./..."}, want: false},
		{name: "test JSON double hyphen", args: []string{"test", "--json=TRUE", "./..."}, want: false},
		{name: "test JSON false", args: []string{"test", "-json=false", "./..."}, want: true},
		{name: "test JSON numeric false", args: []string{"test", "-json=0", "./..."}, want: true},
		{name: "install", args: []string{"install", "./cmd/..."}, want: true},
		{name: "install with trace flags", args: []string{"install", "-v", "-x", "./cmd/..."}, want: true},
		{name: "get", args: []string{"get", "example.com/module@latest"}, want: true},
		{name: "get with flags", args: []string{"get", "-x", "example.com/module@latest"}, want: true},
		{name: "build JSON", args: []string{"build", "-json", "./..."}, want: false},
		{name: "build JSON explicit", args: []string{"build", "-json=true", "./..."}, want: false},
		{name: "build JSON false", args: []string{"build", "-json=false", "./..."}, want: true},
		{name: "install JSON", args: []string{"install", "-json", "./cmd/..."}, want: false},
		{name: "get JSON", args: []string{"get", "-json", "example.com/module@latest"}, want: false},
		{name: "JSON after terminator is an argument", args: []string{"test", "--", "-json"}, want: true},
		{name: "JSON as flag value", args: []string{"test", "-run", "-json", "./..."}, want: true},
		{name: "global -C build", args: []string{"-C", "app", "build", "./..."}, want: true},
		{name: "global -C=dir test", args: []string{"-C=app", "test", "./..."}, want: true},
		{name: "global -C mod tidy", args: []string{"-C", "app", "mod", "tidy"}, want: true},
		{name: "global -C mod vendor", args: []string{"-C", "app", "mod", "vendor", "-v"}, want: true},
		{name: "global -C env passthrough", args: []string{"-C", "app", "env"}, want: false},
		{name: "mod tidy", args: []string{"mod", "tidy"}, want: true},
		{name: "mod tidy with flags", args: []string{"mod", "tidy", "-v"}, want: true},
		{name: "mod vendor", args: []string{"mod", "vendor"}, want: true},
		{name: "mod vendor with flags", args: []string{"mod", "vendor", "-v"}, want: true},
		{name: "mod download passthrough", args: []string{"mod", "download"}, want: false},
		{name: "mod without action", args: []string{"mod"}, want: false},
		{name: "env passthrough", args: []string{"env"}, want: false},
		{name: "empty", args: nil, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isColorizingCommand(tt.args); got != tt.want {
				t.Fatalf("isColorizingCommand(%q) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}

func TestColorizeModuleStatus(t *testing.T) {
	lines := []string{
		"go: downloading example.com/module v1.2.3",
		"go: finding module for package example.com/module",
		"go: found example.com/module in example.com/module v1.2.3",
		"go: added example.com/module v1.2.3",
		"go: upgraded example.com/module v1.2.3 => v1.2.4",
		"go: downgraded example.com/module v1.2.4 => v1.2.3",
		"go: removed example.com/module v1.2.3",
		"go: warning: example warning",
		"go: error: example error",
		"go: example.test/missing@latest: unrecognized import path \"example.test/missing\"",
		"go: no dependencies to vendor",
		"unused example.com/module",
	}
	for _, line := range lines {
		t.Run(line, func(t *testing.T) {
			if got := colorizeStatus(line); got == line {
				t.Fatalf("colorizeStatus(%q) did not add color", line)
			}
		})
	}
}
