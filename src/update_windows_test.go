//go:build windows

package main

import (
	"strings"
	"testing"
)

func TestQuoteWindowsArg(t *testing.T) {
	cases := []struct{ in, want string }{
		{"--tray", "--tray"},
		{"", `""`},
		{`C:\Program Files\Triangulet Plus\app.exe`, `"C:\Program Files\Triangulet Plus\app.exe"`},
		{`a"b`, `"a\"b"`},
		{`C:\path with space\`, `"C:\path with space\\"`},
	}
	for _, tc := range cases {
		if got := quoteWindowsArg(tc.in); got != tc.want {
			t.Errorf("quoteWindowsArg(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestWindowsUpdateHelperWaitsForOldProcess(t *testing.T) {
	script, err := updateHelperScript(windowsUpdatePlan{
		Target:   `C:\Program Files\Triangulet Plus\TrianguletOpener.exe`,
		Source:   `C:\Users\test\AppData\update-new`,
		Staged:   `C:\Program Files\Triangulet Plus\TrianguletOpener.exe.update-new`,
		ParentID: 1234,
		Args:     []string{"--tray", "--updated"},
		Log:      `C:\Users\test\AppData\update-helper-error.log`,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Get-Process -Id $parentId", "Wait-Process", "Timeout 120", "did not exit in time", "Copy($plan.Source", "Get-FileHash", "checksum does not match", "File]::Move($plan.Target", "Start-Process -FilePath $plan.Target", "ErrorAction Stop", "ParentID"} {
		if !strings.Contains(script, want) {
			t.Errorf("update helper script missing %q", want)
		}
	}
}

func TestInstallerUpdateHelperWaitsForAppThenRunsSetup(t *testing.T) {
	source := `C:\Users\test\AppData\Triangulet Plus\update-new.exe`
	log := `C:\Users\test\AppData\Triangulet Plus\update-helper-error.log`
	script := installerUpdateHelperScript(source, 4321, log)
	for _, want := range []string{"Wait-Process -Id $parentId -Timeout 120", "Start-Process -FilePath $source", "ArgumentList '/S'", "update-helper-error.log"} {
		if !strings.Contains(script, want) {
			t.Errorf("installer update helper missing %q", want)
		}
	}
}
