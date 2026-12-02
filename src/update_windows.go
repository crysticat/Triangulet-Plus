//go:build windows

package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
)

// cleanupOldExe removes the previous version left behind by an update.
func cleanupOldExe() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	go func() {
		for i := 0; i < 30; i++ {
			if err := os.Remove(exe + ".old"); err == nil || os.IsNotExist(err) {
				return
			}
			time.Sleep(time.Second)
		}
	}()
}

type windowsUpdatePlan struct {
	Target   string   `json:"target"`
	Source   string   `json:"source"`
	Staged   string   `json:"staged"`
	ParentID int      `json:"parentId"`
	Args     []string `json:"args"`
	Log      string   `json:"log"`
}

// quoteWindowsArg follows the Windows command-line quoting rules used by CommandLineToArgvW.
func quoteWindowsArg(s string) string {
	if s != "" && !strings.ContainsAny(s, " \t\n\v\"") {
		return s
	}
	var b strings.Builder
	b.WriteByte('"')
	slashes := 0
	for _, r := range s {
		if r == '\\' {
			slashes++
			continue
		}
		if r == '"' {
			b.WriteString(strings.Repeat("\\", slashes*2+1))
			b.WriteRune(r)
			slashes = 0
			continue
		}
		b.WriteString(strings.Repeat("\\", slashes))
		slashes = 0
		b.WriteRune(r)
	}
	b.WriteString(strings.Repeat("\\", slashes*2))
	b.WriteByte('"')
	return b.String()
}

// updateHelperScript runs outside the application. It waits for the running app to exit,
// copies the download next to the installed executable, swaps it in, and relaunches it.
// This avoids trying to rename a currently-running EXE from inside itself.
func updateHelperScript(plan windowsUpdatePlan) (string, error) {
	raw, err := json.Marshal(plan)
	if err != nil {
		return "", err
	}
	payload := base64.StdEncoding.EncodeToString(raw)
	return `$ErrorActionPreference = 'Stop'
$plan = [System.Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('` + payload + `')) | ConvertFrom-Json
$parentId = [int]$plan.ParentID
if (Get-Process -Id $parentId -ErrorAction SilentlyContinue) {
    try { Wait-Process -Id $parentId -Timeout 120 -ErrorAction Stop } catch {
        if (Get-Process -Id $parentId -ErrorAction SilentlyContinue) {
            try { [System.IO.File]::WriteAllText($plan.Log, 'The previous app process did not exit in time: ' + $_.Exception.Message) } catch {}
            exit 1
        }
    }
}
$old = $plan.Target + '.old'
for ($i = 0; $i -lt 90; $i++) {
    try {
        [System.IO.File]::Copy($plan.Source, $plan.Staged, $true)
        $sourceHash = (Get-FileHash -LiteralPath $plan.Source -Algorithm SHA256).Hash
        if ((Get-FileHash -LiteralPath $plan.Staged -Algorithm SHA256).Hash -ne $sourceHash) { throw 'The staged update checksum does not match the download.' }
        if (Test-Path -LiteralPath $old) { Remove-Item -LiteralPath $old -Force }
        if (Test-Path -LiteralPath $plan.Target) { [System.IO.File]::Move($plan.Target, $old) }
        [System.IO.File]::Move($plan.Staged, $plan.Target)
        $argString = [string]::Join(' ', @($plan.Args))
        Start-Process -FilePath $plan.Target -ArgumentList $argString -WorkingDirectory (Split-Path -Parent $plan.Target) -WindowStyle Hidden -ErrorAction Stop
        Remove-Item -LiteralPath $plan.Source -Force -ErrorAction SilentlyContinue
        exit 0
    } catch {
        if ((Test-Path -LiteralPath $old) -and !(Test-Path -LiteralPath $plan.Target)) {
            try { [System.IO.File]::Move($old, $plan.Target) } catch {}
        }
        Start-Sleep -Milliseconds 500
    }
}
try { [System.IO.File]::WriteAllText($plan.Log, 'The update helper could not replace the application after 90 attempts. Check that the app folder is writable and close any running Triangulet Plus processes.') } catch {}
try { Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.MessageBox]::Show('The update could not be installed. Your previous version was kept. See update-helper-error.log for details.', 'Triangulet Plus update failed', 'OK', 'Warning') | Out-Null } catch {}
exit 1
`, nil
}

// encodePowerShell converts a script to UTF-16LE, as required by powershell.exe -EncodedCommand.
func encodePowerShell(script string) string {
	units := utf16.Encode([]rune(script))
	buf := make([]byte, len(units)*2)
	for i, unit := range units {
		buf[i*2] = byte(unit)
		buf[i*2+1] = byte(unit >> 8)
	}
	return base64.StdEncoding.EncodeToString(buf)
}

// applyUpdate delegates the file replacement to a separate PowerShell process so Windows
// never has to rename the executable while it is still running.
func applyUpdate(newExe string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	staged := exe + ".update-new"
	logPath := filepath.Join(filepath.Dir(newExe), "update-helper-error.log")
	args := make([]string, 0, len(os.Args))
	for _, arg := range os.Args[1:] {
		if arg != "--updated" {
			args = append(args, quoteWindowsArg(arg))
		}
	}
	args = append(args, "--updated")
	plan := windowsUpdatePlan{
		Target: exe, Source: newExe, Staged: staged,
		ParentID: os.Getpid(), Args: args, Log: logPath,
	}
	script, err := updateHelperScript(plan)
	if err != nil {
		return err
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden",
		"-ExecutionPolicy", "Bypass", "-EncodedCommand", encodePowerShell(script))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if err := cmd.Start(); err != nil {
		return errorsNewUpdateHelper(err)
	}
	go func() { _ = cmd.Wait() }()
	// The helper is waiting for this process to exit before replacing the executable.
	pPostMessage.Call(trayHwnd, wmPopupCmd, 3, 0)
	return nil
}

func errorsNewUpdateHelper(err error) error {
	return fmt.Errorf("could not start the Windows update helper: %w", err)
}
