//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

func openInExplorerOS(path string, selectItem bool) error {
	cmdline := `explorer.exe /select,"` + path + `"`
	if !selectItem {
		cmdline = `explorer.exe "` + path + `"`
	}
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: cmdline}
	return cmd.Start()
}

func openPathOS(path string, isDir bool) error {
	if isDir {
		return openInExplorerOS(path, false)
	}
	cmdline := `rundll32.exe url.dll,FileProtocolHandler "` + path + `"`
	cmd := exec.Command("rundll32.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: cmdline}
	return cmd.Start()
}
