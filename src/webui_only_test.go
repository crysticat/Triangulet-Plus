//go:build !windows

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWebPageHasTrians(t *testing.T) {
	if bytes.Contains(webPage, []byte("__TRIANS__")) || !bytes.Contains(webPage, []byte(`"n":"Dark Web"`)) {
		t.Fatal("trian list not filled into the dashboard")
	}
}

// The dashboard script must at least parse (a typo once broke the whole Mac dashboard).
func TestDashboardScriptParses(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	i := bytes.Index(webPage, []byte("<script>"))
	j := bytes.LastIndex(webPage, []byte("</script>"))
	if i < 0 || j < i {
		t.Fatal("no script in dashboard")
	}
	f := filepath.Join(t.TempDir(), "dash.js")
	if err := os.WriteFile(f, webPage[i+8:j], 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(node, "--check", f).CombinedOutput(); err != nil {
		t.Fatalf("dashboard script does not parse: %s", out)
	}
}
