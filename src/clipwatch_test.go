package main

import (
	"os"
	"strings"
	"testing"
)

func TestTokenFromClip(t *testing.T) {
	if tok, ok := tokenFromClip(" " + testJWT + "\n"); !ok || tok != testJWT {
		t.Fatalf("got %q %v", tok, ok)
	}
	for _, bad := range []string{"", "hello world", "my token is " + testJWT + " ok", testJWT + "\nsecond line", strings.Repeat("a", 3000)} {
		if _, ok := tokenFromClip(bad); ok {
			t.Fatalf("%q should not count as a token", bad)
		}
	}
}

func TestBookmarkletOnDashboard(t *testing.T) {
	b, _ := os.ReadFile("webui.html")
	if !strings.Contains(string(b), "__BOOKMARKLET__") {
		t.Fatal("dashboard has no bookmarklet slot")
	}
}
