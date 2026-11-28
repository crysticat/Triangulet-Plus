//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

func clipboardText() string {
	if runtime.GOOS != "darwin" {
		return ""
	}
	b, err := exec.Command("pbpaste").Output()
	if err != nil || len(b) > 8192 {
		return ""
	}
	return string(b)
}
