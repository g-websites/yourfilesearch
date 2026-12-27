//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

func openInExplorerOS(path string, selectItem bool) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", "-R", path).Start()
	}
	return exec.Command("xdg-open", path).Start()
}

func openPathOS(path string, isDir bool) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", path).Start()
	}
	return exec.Command("xdg-open", path).Start()
}
