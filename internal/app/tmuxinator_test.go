package app

import (
	"testing"
)

func TestFormatCommandLine(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"nvim", "plan/tasks.md"}, "nvim plan/tasks.md"},
		{[]string{"bun", "run", "dev"}, "bun run dev"},
		{[]string{"echo", "hello world"}, "echo 'hello world'"},
		{[]string{"echo", "hello'world"}, "echo 'hello'\\''world'"},
		{[]string{"", "empty"}, "'' empty"},
	}

	for _, tt := range tests {
		got := formatCommandLine(tt.args)
		if got != tt.want {
			t.Errorf("formatCommandLine(%v) = %q; want %q", tt.args, got, tt.want)
		}
	}
}

func TestEscapePath(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"/usr/local/bin", "/usr/local/bin"},
		{"/path/with spaces", "'/path/with spaces'"},
		{"/path/with'quote", "'/path/with'\\''quote'"},
	}

	for _, tt := range tests {
		got := escapePath(tt.path)
		if got != tt.want {
			t.Errorf("escapePath(%q) = %q; want %q", tt.path, got, tt.want)
		}
	}
}

func TestFormatYAMLString(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{"simple", "simple"},
		{"spaced string", "\"spaced string\""},
		{"with:colon", "\"with:colon\""},
		{"with\\backslash", "\"with\\\\backslash\""},
		{"with\"quote", "\"with\\\"quote\""},
	}

	for _, tt := range tests {
		got := formatYAMLString(tt.s)
		if got != tt.want {
			t.Errorf("formatYAMLString(%q) = %q; want %q", tt.s, got, tt.want)
		}
	}
}

func TestIsShell(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"zsh", true},
		{"bash", true},
		{"sh", true},
		{"fish", true},
		{"nu", true},
		{"nvim", false},
		{"lazygit", false},
	}

	for _, tt := range tests {
		got := isShell(tt.name)
		if got != tt.want {
			t.Errorf("isShell(%q) = %t; want %t", tt.name, got, tt.want)
		}
	}
}
