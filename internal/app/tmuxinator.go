package app

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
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
	Layout  string
	Panes   []string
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
	Force  bool
}

// SaveSession queries the active tmux session and generates a tmuxinator config.
func (a *App) SaveSession(opt SaveSessionOption) error {
	if !opt.Stdout {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get user home directory: %w", err)
		}
		configPath := filepath.Join(homeDir, ".config", "tmuxinator", fmt.Sprintf("%s.yml", opt.Name))
		if _, err := os.Stat(configPath); err == nil && !opt.Force {
			if opt.Edit {
				ed := editor.New("")
				if err := ed.Open(configPath); err != nil {
					return fmt.Errorf("failed to open editor: %w", err)
				}
				return nil
			}
			fmt.Printf("Tmuxinator profile %q already exists use -f to overwrite -e to edit\n", opt.Name)
			return nil
		}
	}

	// 1. Get current tmux session name
	sessionName, err := getCurrentSessionName()
	if err != nil {
		return fmt.Errorf("could not detect current tmux session: %w", err)
	}

	// 2. List all panes in the session
	panes, err := listPanes(sessionName)
	if err != nil {
		return fmt.Errorf("failed to list tmux panes: %w", err)
	}

	if len(panes) == 0 {
		return fmt.Errorf("no panes found in tmux session %q", sessionName)
	}

	// 3. Group panes by windowIndex
	type windowGroup struct {
		index  int
		name   string
		layout string
		panes  []tmuxPane
	}
	groupsMap := make(map[int]*windowGroup)
	var windowIndices []int

	for _, p := range panes {
		g, exists := groupsMap[p.windowIndex]
		if !exists {
			g = &windowGroup{
				index:  p.windowIndex,
				name:   p.windowName,
				layout: p.windowLayout,
			}
			groupsMap[p.windowIndex] = g
			windowIndices = append(windowIndices, p.windowIndex)
		}
		g.panes = append(g.panes, p)
	}

	// Sort windowIndices to preserve window order
	sort.Ints(windowIndices)

	// Sort each window's panes by paneIndex
	for _, g := range groupsMap {
		sort.Slice(g.panes, func(i, j int) bool {
			return g.panes[i].paneIndex < g.panes[j].paneIndex
		})
	}

	// Determine session root (using the first window's first pane path as default)
	firstWindowIndex := windowIndices[0]
	sessionRoot := groupsMap[firstWindowIndex].panes[0].currentPath

	// 4. Construct WindowInfo items
	var yamlWindows []WindowInfo
	for _, wIdx := range windowIndices {
		g := groupsMap[wIdx]

		if len(g.panes) == 1 {
			p := g.panes[0]
			cmdStr := getPaneCommand(p.panePID, p.currentCommand, opt.Name)
			var finalCmd string
			if p.currentPath == sessionRoot {
				finalCmd = cmdStr
			} else {
				if cmdStr == "" {
					finalCmd = fmt.Sprintf("cd %s", escapePath(p.currentPath))
				} else {
					finalCmd = fmt.Sprintf("cd %s && %s", escapePath(p.currentPath), cmdStr)
				}
			}
			yamlWindows = append(yamlWindows, WindowInfo{
				Name:    formatYAMLString(g.name),
				Command: formatYAMLString(finalCmd),
			})
		} else {
			var yamlPanes []string
			for _, p := range g.panes {
				cmdStr := getPaneCommand(p.panePID, p.currentCommand, opt.Name)
				var finalCmd string
				if p.currentPath == sessionRoot {
					finalCmd = cmdStr
				} else {
					if cmdStr == "" {
						finalCmd = fmt.Sprintf("cd %s", escapePath(p.currentPath))
					} else {
						finalCmd = fmt.Sprintf("cd %s && %s", escapePath(p.currentPath), cmdStr)
					}
				}
				yamlPanes = append(yamlPanes, formatYAMLString(finalCmd))
			}
			yamlWindows = append(yamlWindows, WindowInfo{
				Name:   formatYAMLString(g.name),
				Layout: formatYAMLString(g.layout),
				Panes:  yamlPanes,
			})
		}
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

type tmuxPane struct {
	windowIndex    int
	windowName     string
	windowLayout   string
	paneIndex      int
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

func listPanes(sessionName string) ([]tmuxPane, error) {
	formatStr := "#{window_index}\t#{window_name}\t#{window_layout}\t#{pane_index}\t#{pane_current_path}\t#{pane_current_command}\t#{pane_pid}"
	cmd := exec.Command("tmux", "list-panes", "-s", "-t", sessionName, "-F", formatStr)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	var panes []tmuxPane
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 7 {
			continue
		}
		wIdx, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		pIdx, err := strconv.Atoi(parts[3])
		if err != nil {
			continue
		}
		pid, err := strconv.Atoi(parts[6])
		if err != nil {
			continue
		}
		panes = append(panes, tmuxPane{
			windowIndex:    wIdx,
			windowName:     parts[1],
			windowLayout:   parts[2],
			paneIndex:      pIdx,
			currentPath:    parts[4],
			currentCommand: parts[5],
			panePID:        pid,
		})
	}
	return panes, nil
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

func isCircularCommand(cmdStr string, args []string, ymlName string) bool {
	ymlName = strings.TrimSpace(ymlName)
	var ymlFile string
	if ymlName != "" {
		ymlFile = ymlName + ".yml"
	}

	if len(args) == 0 && cmdStr != "" {
		args = strings.Fields(cmdStr)
	}

	if len(args) == 0 {
		return false
	}

	isNator := func(token string) bool {
		base := filepath.Base(token)
		return base == "nator"
	}

	isYml := func(token string) bool {
		if ymlName == "" {
			return false
		}
		base := filepath.Base(token)
		return base == ymlName || base == ymlFile
	}

	exe := args[0]
	if isNator(exe) || isYml(exe) {
		return true
	}

	if filepath.Base(exe) == "tmuxinator" {
		for _, arg := range args[1:] {
			if isYml(arg) || arg == ymlName {
				return true
			}
		}
	}

	for _, arg := range args[1:] {
		if isYml(arg) {
			return true
		}
	}

	return false
}

func getPaneCommand(panePID int, currentCmd string, ymlName string) string {
	if isCircularCommand(currentCmd, nil, ymlName) {
		return ""
	}

	tpgid, err := getForegroundPID(panePID)
	if err != nil || tpgid <= 0 {
		cmd := sanitizeCommand(currentCmd)
		if isCircularCommand(cmd, nil, ymlName) {
			return ""
		}
		return cmd
	}

	cmdlineBytes, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", tpgid))
	if err != nil || len(cmdlineBytes) == 0 {
		cmd := sanitizeCommand(currentCmd)
		if isCircularCommand(cmd, nil, ymlName) {
			return ""
		}
		return cmd
	}

	parts := bytes.Split(cmdlineBytes, []byte{0})
	var args []string
	for _, part := range parts {
		if len(part) > 0 {
			args = append(args, string(part))
		}
	}

	if len(args) == 0 {
		cmd := sanitizeCommand(currentCmd)
		if isCircularCommand(cmd, nil, ymlName) {
			return ""
		}
		return cmd
	}

	if isCircularCommand("", args, ymlName) {
		return ""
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
	name = strings.TrimPrefix(name, "-")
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
