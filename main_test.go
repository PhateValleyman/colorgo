package main

import "testing"

func TestIsColorizingCommand(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{name: "build", args: []string{"build", "./..."}, want: true},
		{name: "test", args: []string{"test", "./..."}, want: true},
		{name: "test JSON", args: []string{"test", "-json", "./..."}, want: false},
		{name: "test JSON explicit", args: []string{"test", "-json=true", "./..."}, want: false},
		{name: "install", args: []string{"install", "./cmd/..."}, want: true},
		{name: "get", args: []string{"get", "example.com/module@latest"}, want: true},
		{name: "mod tidy", args: []string{"mod", "tidy"}, want: true},
		{name: "mod tidy with flags", args: []string{"mod", "tidy", "-v"}, want: true},
		{name: "mod vendor", args: []string{"mod", "vendor"}, want: true},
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
	}
	for _, line := range lines {
		t.Run(line, func(t *testing.T) {
			if got := colorizeStatus(line); got == line {
				t.Fatalf("colorizeStatus(%q) did not add color", line)
			}
		})
	}
}
