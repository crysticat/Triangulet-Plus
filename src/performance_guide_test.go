package main

import (
	"strings"
	"testing"
)

func TestPerformanceGuideCopyContent(t *testing.T) {
	for _, phrase := range []string{"1. Measure first", "2. Prefer a server-supported batch", "3. Keep opening work separate", "4. Use only modest, bounded concurrency", "5. Avoid redundant work"} {
		if !strings.Contains(performanceOptimizationChecklist, phrase) {
			t.Errorf("optimization checklist missing %q", phrase)
		}
	}
	for _, phrase := range []string{"F12", "Network tab", "Timing", "Waiting for server response", "429", "cookies", "Authorization"} {
		if !strings.Contains(performanceNetworkMeasurementGuide, phrase) {
			t.Errorf("Network measurement guide missing %q", phrase)
		}
	}
}
