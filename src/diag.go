package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Diagnostics builds a concise, paste-ready support report without credentials.
func Diagnostics(s Snapshot) string {
	var b strings.Builder
	fmt.Fprintf(&b, "=== Triangulet Plus support report ===\n")
	fmt.Fprintf(&b, "version=%s platform=%s/%s\n", appVersion, runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(&b, "running=%v mode=%s capsule=%s workers=%d workersRunning=%d delay=%.1fms inflight=%d\n", s.Running, s.Mode, s.Capsule, s.Workers, s.WorkersRunning, s.DelayMs, s.InFlight)
	fmt.Fprintf(&b, "tokenConfigured=%v loggedIn=%v opened=%d perMin=%d coins=%d\n", s.HasToken, s.HasAcct, s.Opened, int(s.PerMin), s.Coins)
	fmt.Fprintf(&b, "collection=%d/%d autoUpdate=%v keepAwake=%v downtime=%q paused=%v\n", s.Collected, s.TotalTrians, s.AutoUpdate, s.KeepAwake, s.DownText, s.Down)
	if info := safeDiagnosticStatus(s.Info); info != "" {
		fmt.Fprintf(&b, "login/status=%s\n", info)
	}
	if notice := safeDiagnosticStatus(s.Notice); notice != "" {
		fmt.Fprintf(&b, "appNotice=%s\n", notice)
	}
	fmt.Fprintf(&b, "ETA rate=%.1f/s luckPulls=%d/%d\n", s.ETA.Rate, s.Luck.Pulls, s.Luck.AllPulls)
	for _, g := range s.ETA.Groups {
		fmt.Fprintf(&b, "  collection %s: missing=%d noOdds=%d packs=%.0f hardest=%s (%.3f%%)\n", g.Name, g.Missing, g.NoOdds, g.Packs, g.Hardest, g.HardestP)
	}
	for _, row := range s.Luck.Rows {
		fmt.Fprintf(&b, "  luck %s: got=%d expected=%.1f luckierThan=%.0f%%\n", row.Rarity, row.Actual, row.Expected, row.Pct)
	}
	b.WriteString("\n")
	b.WriteString(cloudflareDiagnostic())
	return b.String()
}

// DiagnosticsForHub adds the recent app log to the report. Secret-like values are
// scrubbed before the text is returned to either the native UI or dashboard.
func DiagnosticsForHub(h *Hub) string {
	if h == nil || h.primary == nil {
		return Diagnostics(Snapshot{})
	}
	report := Diagnostics(h.Snapshot())
	logText := readDiagnosticLog(filepath.Join(h.primary.dir, "opener.log"))
	report += "\n=== Recent app log (latest 40 lines; secret values redacted) ===\n"
	if logText == "" {
		report += "(opener.log is not present yet)\n"
	} else {
		report += logText
		if !strings.HasSuffix(report, "\n") {
			report += "\n"
		}
	}
	report += "\n=== Suggested next step ===\n"
	report += "If the endpoint is returning a Cloudflare browser-check page, complete the check on the website and click Refresh once in the app. The website's browser clearance may not apply to the app's native HTTP client. Do not repeatedly paste your token. This report never includes the token or password.\n"
	return report
}

func cloudflareDiagnostic() string {
	cloudflareGate.Lock()
	now := time.Now()
	until, detectedAt := cloudflareGate.until, cloudflareGate.detectedAt
	status, endpoint, lastRetry := cloudflareGate.status, cloudflareGate.endpoint, cloudflareGate.lastManualRetry
	paused := now.Before(until)
	remaining := time.Duration(0)
	if paused {
		remaining = until.Sub(now).Round(time.Second)
	}
	cloudflareGate.Unlock()

	var b strings.Builder
	b.WriteString("=== Cloudflare request gate ===\n")
	if detectedAt.IsZero() {
		b.WriteString("challengeDetected=false\n")
		return b.String()
	}
	fmt.Fprintf(&b, "challengeDetected=true httpStatus=%d endpoint=%s detectedAt=%s\n", status, endpoint, detectedAt.Local().Format(time.RFC3339))
	fmt.Fprintf(&b, "requestsPaused=%v cooldownRemaining=%s\n", paused, remaining)
	if !lastRetry.IsZero() {
		fmt.Fprintf(&b, "lastManualRefreshRetry=%s\n", lastRetry.Local().Format(time.RFC3339))
	}
	return b.String()
}

var (
	diagJWT = regexp.MustCompile(`eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+`)
	diagAuthHeader = regexp.MustCompile(`(?i)(authorization\s*[:=]\s*)(?:bearer\s+)?[^\s,;]+`)
	diagSecretKV = regexp.MustCompile(`(?i)(password|passwd|secret|token|webhook(?:url)?|ntfy(?:topic)?|username|user)\s*([=:]\s*|\s+)([^\s,;]+)`)
	diagURLSecret = regexp.MustCompile(`(?i)([?&](?:token|password|secret|key|authorization)=)[^&\s]+`)
)

func safeDiagnosticStatus(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(strings.ToLower(s), "logged in as ") {
		return "logged in (account name hidden)"
	}
	return redactDiagnosticSecrets(s)
}

func redactDiagnosticSecrets(s string) string {
	s = diagJWT.ReplaceAllString(s, "[REDACTED_JWT]")
	s = diagAuthHeader.ReplaceAllString(s, "$1[REDACTED]")
	s = diagSecretKV.ReplaceAllString(s, "$1$2[REDACTED]")
	s = diagURLSecret.ReplaceAllString(s, "$1[REDACTED]")
	return s
}

func readDiagnosticLog(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) == 0 {
		return ""
	}
	const maxBytes = 24 * 1024
	if len(raw) > maxBytes {
		raw = raw[len(raw)-maxBytes:]
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\r\n"), "\n")
	if len(lines) > 40 {
		lines = lines[len(lines)-40:]
	}
	for i, line := range lines {
		line = strings.TrimSpace(line)
		lower := strings.ToLower(line)
		if strings.Contains(lower, "password") || strings.Contains(lower, "username") || strings.Contains(lower, "webhook") {
			lines[i] = "[sensitive log line omitted]"
			continue
		}
		lines[i] = redactDiagnosticSecrets(line)
	}
	return strings.Join(lines, "\n")
}
