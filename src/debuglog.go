package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// exportDebugLog copies the app's existing safe diagnostic log to the Desktop.
// Tokens and passwords are never written by these debug events.
func exportDebugLog(dataDir string) (string, error) {
	source := filepath.Join(dataDir, "opener.log")
	b, err := os.ReadFile(source)
	if err != nil {
		return "", fmt.Errorf("the app log has not been created yet: %w", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	destDir := filepath.Join(home, "Desktop")
	if st, err := os.Stat(destDir); err != nil || !st.IsDir() {
		destDir = dataDir
	}
	name := "TrianguletPlus-v49-debug-" + time.Now().Format("20060102-150405") + ".log"
	dest := filepath.Join(destDir, name)
	if err := os.WriteFile(dest, b, 0o600); err != nil {
		return "", err
	}
	return dest, nil
}
