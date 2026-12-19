//go:build !windows

package main

import (
	"bytes"
	"regexp"
	"runtime"
)

// The release file for a Mac is a bare program named like TrianguletPlus-mac-arm64-v61
// (or -amd64-) alongside the .app bundle ZIP.
var macAsset = regexp.MustCompile(`^Triangulet(Opener|Plus)-mac-` + runtime.GOARCH + `-v[0-9.]+$`)

var assetMatch = func(name string) bool { return macAsset.MatchString(name) }

func expectedUpdateAssetName(tag string) string {
	return "TrianguletOpener-mac-" + runtime.GOARCH + "-" + tag
}

func legacyUpdateAssetName(tag string) string { return "" }

// looksExecutable checks for a Mach-O (Mac) or ELF (Linux) header.
var looksExecutable = func(b []byte) bool {
	for _, m := range [][]byte{
		{0xcf, 0xfa, 0xed, 0xfe}, // Mach-O 64-bit
		{0xca, 0xfe, 0xba, 0xbe}, // Mach-O universal
		{0x7f, 'E', 'L', 'F'},
	} {
		if bytes.HasPrefix(b, m) {
			return true
		}
	}
	return false
}
