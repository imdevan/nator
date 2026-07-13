---
title: Tmuxinator-nator
description: A simple cli to create tmuxinator yml files for your current tmux session
---


A simple cli to create tmuxinator yml files for your current tmux session

# Usage

```bash
nator <name> [flags]
```

Creates a tmuxinator configuration at `~/.config/tmuxinator/<name>.yml` capturing the current tmux session layout and running processes.

### Flags
* `-e`, `--edit`: Open the created configuration in your editor (uses `$VISUAL` or `$EDITOR`) for manual adjustments.


