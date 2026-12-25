package wezterm

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func configureProcess(cmd *exec.Cmd) {
	// Prevent a new console window for every snapshot when running without a console.
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}

	// On Windows, WezTerm 20240203 discovers a relative gui-sock-<pid>
	// when launched from Explorer, outside the original WezTerm session.
	// Run the CLI in the socket directory without changing the server's cwd.
	if os.Getenv("WEZTERM_UNIX_SOCKET") == "" {
		if home, err := os.UserHomeDir(); err == nil {
			dir := filepath.Join(home, ".local", "share", "wezterm")
			if info, err := os.Stat(dir); err == nil && info.IsDir() {
				cmd.Dir = dir
			}
		}
	}
}
