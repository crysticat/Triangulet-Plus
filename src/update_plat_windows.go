//go:build windows

package main

import "regexp"

// Windows updates use the self-contained Setup installer so installed and portable copies
// are upgraded through the same supported installation path.
var winAsset = regexp.MustCompile(`(?i)^TrianguletPlus-Setup-v[0-9.]+\.exe//go:build windows

package main

import "regexp"

)

var assetMatch = func(name string) bool { return winAsset.MatchString(name) }

// looksExecutable checks for the "MZ" header every Windows program starts with.
var looksExecutable = func(b []byte) bool { return len(b) > 1 && b[0] == 'M' && b[1] == 'Z' }
