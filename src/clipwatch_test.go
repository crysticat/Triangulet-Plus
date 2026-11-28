package main

import (
	"net/http"
	"net/http/httptest"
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

func TestTokenHandlerOriginCheck(t *testing.T) {
	t.Setenv("TRIOPENER_DIR", t.TempDir())
	h := NewHub(dataDir())
	srv := httptest.NewServer(h.tokenHandler())
	defer srv.Close()
	post := func(origin, body string) int {
		req, _ := http.NewRequest("POST", srv.URL+"/token", strings.NewReader(body))
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if c := post("https://evil.example", testJWT); c != 403 {
		t.Fatalf("other site: %d", c)
	}
	if c := post("", testJWT); c != 403 {
		t.Fatalf("no origin: %d", c)
	}
	if h.Snapshot().HasToken {
		t.Fatal("token accepted from the wrong place")
	}
	if c := post("https://tri.pengpowers.xyz", "junk"); c != 400 {
		t.Fatalf("junk: %d", c)
	}
	if c := post("https://tri.pengpowers.xyz", testJWT); c != 204 {
		t.Fatalf("site: %d", c)
	}
	if !h.Snapshot().HasToken {
		t.Fatal("token not stored")
	}
}
