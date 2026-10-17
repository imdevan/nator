package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"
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
		{"-zsh", true},
		{"bash", true},
		{"-bash", true},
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

func TestTemplateRendering(t *testing.T) {
	sessionInfo := SessionInfo{
		Name: "test_multi",
		Root: "/home/devy/workspace",
		Windows: []WindowInfo{
			{
				Name:    "single",
				Command: "nvim",
			},
			{
				Name:   "multi",
				Layout: "main-vertical",
				Panes: []string{
					"lazygit",
					"bun run dev",
				},
			},
		},
	}

	tmpl, err := template.New("tmuxinator").Parse(tmuxinatorTemplate)
	if err != nil {
		t.Fatalf("failed to parse template: %v", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, sessionInfo); err != nil {
		t.Fatalf("failed to execute template: %v", err)
	}

	got := buf.String()
	want := `name: test_multi
root: /home/devy/workspace

windows:
  - single: nvim
  - multi:
      layout: main-vertical
      panes:
        - lazygit
        - bun run dev
`

	if got != want {
		t.Errorf("got template output:\n%q\nwant:\n%q", got, want)
	}
}

func TestSaveSessionFileExists(t *testing.T) {
	// Create temporary home directory
	tmpDir := t.TempDir()

	// Override HOME environment variable
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	// Create the ~/.config/tmuxinator directory
	tmuxinatorDir := filepath.Join(tmpDir, ".config", "tmuxinator")
	if err := os.MkdirAll(tmuxinatorDir, 0755); err != nil {
		t.Fatalf("failed to create temp tmuxinator dir: %v", err)
	}

	// Create a dummy config file
	configPath := filepath.Join(tmuxinatorDir, "test_session.yml")
	if err := os.WriteFile(configPath, []byte("dummy config"), 0644); err != nil {
		t.Fatalf("failed to write dummy config: %v", err)
	}

	a := New()

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Test without Force flag (should print message and return nil)
	err := a.SaveSession(SaveSessionOption{
		Name:  "test_session",
		Force: false,
	})

	// Restore stdout
	w.Close()
	var buf bytes.Buffer
	buf.ReadFrom(r)
	os.Stdout = oldStdout

	if err != nil {
		t.Fatalf("expected no error when file already exists without Force, got: %v", err)
	}

	gotMsg := buf.String()
	wantMsg := `Tmuxinator profile "test_session" already exists use -f to overwrite -e to edit`
	if !strings.Contains(gotMsg, wantMsg) {
		t.Errorf("expected stdout to contain %q, got: %q", wantMsg, gotMsg)
	}

	// Test with Force flag (should bypass existence check; may succeed or fail depending on if tmux is running, but must not return the existence message)
	err = a.SaveSession(SaveSessionOption{
		Name:  "test_session",
		Force: true,
	})
	// Since we are forcing, we shouldn't get the "already exists" output message or error
	if err != nil && strings.Contains(err.Error(), "already exists") {
		t.Errorf("expected tmux error or success to bypass existence check, but got existence error: %v", err)
	}

	// Test with Edit: true and Force: false (should open in editor and return nil)
	// We'll set VISUAL to "true" command which does nothing and returns 0 exit code
	oldVisual := os.Getenv("VISUAL")
	oldEditor := os.Getenv("EDITOR")
	os.Setenv("VISUAL", "true")
	os.Setenv("EDITOR", "")
	defer func() {
		os.Setenv("VISUAL", oldVisual)
		os.Setenv("EDITOR", oldEditor)
	}()

	err = a.SaveSession(SaveSessionOption{
		Name:  "test_session",
		Edit:  true,
		Force: false,
	})
	if err != nil {
		t.Fatalf("expected no error when opening existing file in editor, got: %v", err)
	}
}

func TestIsCircularCommand(t *testing.T) {
	tests := []struct {
		name     string
		cmdStr   string
		args     []string
		ymlName  string
		expected bool
	}{
		{
			name:     "nator standalone",
			cmdStr:   "nator",
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "nator with args",
			cmdStr:   "nator work",
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "nator path",
			cmdStr:   "/usr/local/bin/nator work",
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "yml file standalone",
			cmdStr:   "work.yml",
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "yml file path",
			cmdStr:   "./work.yml",
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "bash running yml file",
			cmdStr:   "bash work.yml",
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "tmuxinator running ymlName",
			cmdStr:   "tmuxinator start work",
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "tmuxinator running yml file",
			cmdStr:   "tmuxinator start work.yml",
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "unrelated command",
			cmdStr:   "vim work.go",
			ymlName:  "work",
			expected: false,
		},
		{
			name:     "unrelated command containing nator in word",
			cmdStr:   "go build -o bin/nator",
			ymlName:  "work",
			expected: false,
		},
		{
			name:     "args: nator standalone",
			args:     []string{"nator"},
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "args: nator with args",
			args:     []string{"nator", "work"},
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "args: nator path",
			args:     []string{"/usr/local/bin/nator", "work"},
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "args: yml file standalone",
			args:     []string{"work.yml"},
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "args: yml file path",
			args:     []string{"./work.yml"},
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "args: bash running yml file",
			args:     []string{"bash", "work.yml"},
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "args: tmuxinator running ymlName",
			args:     []string{"tmuxinator", "start", "work"},
			ymlName:  "work",
			expected: true,
		},
		{
			name:     "args: unrelated command",
			args:     []string{"vim", "work.go"},
			ymlName:  "work",
			expected: false,
		},
		{
			name:     "args: unrelated command containing nator in word",
			args:     []string{"go", "build", "-o", "bin/nator"},
			ymlName:  "work",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isCircularCommand(tt.cmdStr, tt.args, tt.ymlName)
			if got != tt.expected {
				t.Errorf("isCircularCommand(%q, %v, %q) = %t; expected %t", tt.cmdStr, tt.args, tt.ymlName, got, tt.expected)
			}
		})
	}
}

