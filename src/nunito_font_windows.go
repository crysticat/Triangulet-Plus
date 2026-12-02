//go:build windows

package main

import (
	"embed"
	"syscall"
	"unsafe"
)

// The release workflow downloads the licensed Titan One variable font into assets
// before building the Windows executable. The wildcard keeps local source builds
// working even when the binary font asset has not been downloaded.

//go:embed assets/*
var titanOneAssets embed.FS

var (
	titanOneFontBytes []byte
	titanOneFontHandle uintptr
)

func init() {
	data, err := titanOneAssets.ReadFile("assets/TitanOne.ttf")
	if err != nil || len(data) == 0 {
		return
	}
	proc := syscall.NewLazyDLL("gdi32.dll").NewProc("AddFontMemResourceEx")
	var fontsAdded uint32
	handle, _, _ := proc.Call(
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)),
		0,
		uintptr(unsafe.Pointer(&fontsAdded)),
	)
	if handle != 0 {
		titanOneFontBytes = data
		titanOneFontHandle = handle
	}
}
