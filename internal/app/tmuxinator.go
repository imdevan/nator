package app

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"

	"github.com/nator/internal/adapters/editor"
)

//go:embed tmuxinator.yml.tmpl
var tmuxinatorTemplate string

// WindowInfo holds information about a single window for the template.
type WindowInfo struct {
	Name    string
	Command string
}

// SessionInfo holds all session details for the template.
type SessionInfo struct {
	Name    string
	Root    string
	Windows []WindowInfo
}

// SaveSessionOption holds options for the SaveSession command.
type SaveSessionOption struct {
	Name   string
	Edit   bool
	Stdout bool
}

// SaveSession queries the active tmux session and generates a tmuxinator config.
func (a *App) SaveSession(opt SaveSessionOption) error {
	// 1. Get current tmux session name
	sessionName, err := getCurrentSessionName()
	if err != nil {
		return fmt.Errorf("could not detect current tmux session: %w", err)
	}

	// 2. List windows in the session
	windows, err := listWindows(sessionName)
	if err != nil {
		return fmt.Errorf("failed to list tmux windows: %w", err)
	}

	if len(windows) == 0 {
		return fmt.Errorf("no windows found in tmux session %q", sessionName)
	}

	// 3. Determine session root (using first window's path as default)
	sessionRoot := windows[0].currentPath

	// 4. Construct WindowInfo items
	var yamlWindows []WindowInfo
	for _, w := range windows {
		// Resolve foreground command running in the window's active pane
		cmdStr := getPaneCommand(w.panePID, w.currentCommand)

		// Formulate tmuxinator command
		var finalCmd string
		if w.currentPath == sessionRoot {
			finalCmd = cmdStr
		} else {
			if cmdStr == "" {
				finalCmd = fmt.Sprintf("cd %s", escapePath(w.currentPath))
			} else {
				finalCmd = fmt.Sprintf("cd %s && %s", escapePath(w.currentPath), cmdStr)
			}
		}

		yamlWindows = append(yamlWindows, WindowInfo{
			Name:    formatYAMLString(w.name),
			Command: formatYAMLString(finalCmd),
		})
	}

	sessionInfo := SessionInfo{
		Name:    formatYAMLString(opt.Name),
		Root:    formatYAMLString(sessionRoot),
		Windows: yamlWindows,
	}

	// 5. Render YAML
	tmpl, err := template.New("tmuxinator").Parse(tmuxinatorTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, sessionInfo); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	// 6. Write or print
	var configPath string
	if opt.Stdout {
		fmt.Print(buf.String())
	} else {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get user home directory: %w", err)
		}
		tmuxinatorDir := filepath.Join(homeDir, ".config", "tmuxinator")
		if err := os.MkdirAll(tmuxinatorDir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %q: %w", tmuxinatorDir, err)
		}
		configPath = filepath.Join(tmuxinatorDir, fmt.Sprintf("%s.yml", opt.Name))
		if err := os.WriteFile(configPath, buf.Bytes(), 0644); err != nil {
			return fmt.Errorf("failed to write tmuxinator config: %w", err)
		}
		fmt.Printf("Saved tmuxinator config to %s\n", configPath)
	}

	// 7. Open in editor if requested
	if opt.Edit && configPath != "" {
		ed := editor.New("")
		if err := ed.Open(configPath); err != nil {
			return fmt.Errorf("failed to open editor: %w", err)
		}
	}

	return nil
}

type tmuxWindow struct {
	index          int
	name           string
	currentPath    string
	currentCommand string
	panePID        int
}

func getCurrentSessionName() (string, error) {
	cmd := exec.Command("tmux", "display-message", "-p", "#{session_name}")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("tmux display-message failed (are you inside a tmux session?): %w", err)
	}
	return strings.TrimSpace(out.String()), nil
}

func listWindows(sessionName string) ([]tmuxWindow, error) {
	formatStr := "#{window_index}\t#{window_name}\t#{pane_current_path}\t#{pane_current_command}\t#{pane_pid}"
	cmd := exec.Command("tmux", "list-windows", "-t", sessionName, "-F", formatStr)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	var windows []tmuxWindow
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 5 {
			continue
		}
		idx, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		pid, err := strconv.Atoi(parts[4])
		if err != nil {
			continue
		}
		windows = append(windows, tmuxWindow{
			index:          idx,
			name:           parts[1],
			currentPath:    parts[2],
			currentCommand: parts[3],
			panePID:        pid,
		})
	}
	return windows, nil
}

func getForegroundPID(panePID int) (int, error) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", panePID))
	if err != nil {
		return 0, err
	}
	idx := bytes.LastIndexByte(data, ')')
	if idx == -1 {
		return 0, fmt.Errorf("invalid stat format")
	}
	fields := strings.Fields(string(data[idx+1:]))
	if len(fields) < 6 {
		return 0, fmt.Errorf("invalid stat fields")
	}
	tpgid, err := strconv.Atoi(fields[5])
	if err != nil {
		return 0, err
	}
	return tpgid, nil
}

func getPaneCommand(panePID int, currentCmd string) string {
	tpgid, err := getForegroundPID(panePID)
	if err != nil || tpgid <= 0 {
		return sanitizeCommand(currentCmd)
	}

	cmdlineBytes, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", tpgid))
	if err != nil || len(cmdlineBytes) == 0 {
		return sanitizeCommand(currentCmd)
	}

	parts := bytes.Split(cmdlineBytes, []byte{0})
	var args []string
	for _, part := range parts {
		if len(part) > 0 {
			args = append(args, string(part))
		}
	}

	if len(args) == 0 {
		return sanitizeCommand(currentCmd)
	}

	cmdName := filepath.Base(args[0])
	if isShell(cmdName) {
		if len(args) == 1 || (len(args) == 2 && args[1] == "-i") {
			return ""
		}
		return ""
	}

	return formatCommandLine(args)
}

func sanitizeCommand(cmd string) string {
	if isShell(cmd) {
		return ""
	}
	return cmd
}

func isShell(name string) bool {
	name = strings.ToLower(name)
	switch name {
	case "zsh", "bash", "sh", "fish", "nu", "ash", "csh", "tcsh", "tmux", "zsh-new":
		return true
	}
	return false
}

func formatCommandLine(args []string) string {
	var parts []string
	for _, arg := range args {
		if strings.ContainsAny(arg, " \t\n*?`$\"';&><|()") {
			escaped := strings.ReplaceAll(arg, "'", "'\\''")
			parts = append(parts, "'"+escaped+"'")
		} else if arg == "" {
			parts = append(parts, "''")
		} else {
			parts = append(parts, arg)
		}
	}
	return strings.Join(parts, " ")
}

func escapePath(path string) string {
	if strings.ContainsAny(path, " \t\n*?`$\"';&><|()") {
		escaped := strings.ReplaceAll(path, "'", "'\\''")
		return "'" + escaped + "'"
	}
	return path
}

func formatYAMLString(s string) string {
	if s == "" {
		return ""
	}
	if strings.ContainsAny(s, ":#[]{},!&*|>'\"`@\\ ") {
		escaped := s
		escaped = strings.ReplaceAll(escaped, "\\", "\\\\")
		escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
		return "\"" + escaped + "\""
	}
	return s
}
