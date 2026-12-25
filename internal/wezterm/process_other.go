//go:build !windows

package wezterm

import "os/exec"

func configureProcess(*exec.Cmd) {}
