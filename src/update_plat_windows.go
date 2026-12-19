//go:build windows

package main

import (
	"regexp"
	"strings"
)

var winAsset = regexp.MustCompile(`(?i)^TrianguletPlus-Setup-(v[0-9]+-win-x64|v[0-9]+)\.exe$`)

// expectedUpdateAssetName binds the selected installer to the exact release tag.
// Automatic updates require the canonical name; legacy names are recognized only for release history.
func expectedUpdateAssetName(tag string) string {
	version := strings.TrimLeft(strings.TrimSpace(tag), "vV")
	return "TrianguletPlus-Setup-v" + version + "-win-x64.exe"
}

func legacyUpdateAssetName(tag string) string {
	return "TrianguletPlus-Setup-" + tag + ".exe"
}

var assetMatch = func(name string) bool { return winAsset.MatchString(name) }

// looksExecutable checks for the "MZ" header every Windows program starts with.
var looksExecutable = func(b []byte) bool { return len(b) > 1 && b[0] == 'M' && b[1] == 'Z' }
