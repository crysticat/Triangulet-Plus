package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestVersionNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"v36", "35", true}, {"v35", "35", false}, {"v34", "35", false}, {"v1.2.10", "1.2.9", true}, {"v10", "9", true}, {"junk", "1", false}} {
		if got := versionNewer(c.a, c.b); got != c.want {
			t.Errorf("versionNewer(%q,%q)=%v", c.a, c.b, got)
		}
	}
}

func fakeProgram() []byte {
	b := make([]byte, 600_000)
	if runtime.GOOS == "windows" {
		b[0], b[1] = 'M', 'Z'
	} else {
		copy(b, []byte{0xcf, 0xfa, 0xed, 0xfe})
	}
	return b
}

func relTag(offset int) string {
	parts := parseVer(appVersion)
	if len(parts) == 0 {
		return "v" + appVersion
	}
	parts = append([]int(nil), parts...)
	last := len(parts) - 1
	parts[last] += offset
	if parts[last] < 0 {
		parts[last] = 0
	}
	versionParts := make([]string, len(parts))
	for i, part := range parts {
		versionParts[i] = strconv.Itoa(part)
	}
	return "v" + strings.Join(versionParts, ".")
}

func relVer(offset int) string {
	return strings.TrimPrefix(relTag(offset), "v")
}

func assetForTag(tag string) string {
	if runtime.GOOS == "windows" {
		return "TrianguletPlus-Setup-" + tag + "-win-x64.exe"
	}
	return "TrianguletOpener-mac-" + runtime.GOARCH + "-" + tag
}

func assetFor() string {
	return assetForTag(relTag(0))
}

func TestPublishedReleaseAssetMatchesUpdater(t *testing.T) {
	switch runtime.GOOS {
	case "windows":
		for _, name := range []string{"TrianguletPlus-Setup-v85-win-x64.exe", "TrianguletPlus-Setup-v86-win-x64.exe"} {
			if !assetMatch(name) {
				t.Errorf("Windows updater does not recognize release asset %q", name)
			}
		}
		if assetMatch("TrianguletPlus-v86.exe") || assetMatch("TrianguletPlus-Portable-v86-win-x64.zip") {
			t.Fatal("Windows updater must install the exact Setup package, not a portable or raw executable")
		}
		if expectedUpdateAssetName("v108") != "TrianguletPlus-Setup-v108-win-x64.exe" {
			t.Fatal("Windows updater did not derive the exact canonical installer name")
		}
		if !assetMatch("TrianguletPlus-Setup-v107.exe") {
			t.Fatal("release history should retain compatibility with legacy installer names")
		}
	case "darwin":
		name := "TrianguletPlus-mac-" + runtime.GOARCH + "-v84"
		if !assetMatch(name) {
			t.Fatalf("Mac updater does not recognize v80 release asset %q", name)
		}
		name = "TrianguletPlus-mac-" + runtime.GOARCH + "-v79"
		if !assetMatch(name) {
			t.Fatalf("Mac updater does not recognize v79 release asset %q", name)
		}
		name = "TrianguletPlus-mac-" + runtime.GOARCH + "-v77"
		if !assetMatch(name) {
			t.Fatalf("Mac updater does not recognize v77 release asset %q", name)
		}
		name = "TrianguletPlus-mac-" + runtime.GOARCH + "-v61"
		if !assetMatch(name) {
			t.Fatalf("Mac updater does not recognize release asset %q", name)
		}
	}
}

func TestListPreviousReleases(t *testing.T) {
	prog := fakeProgram()
	sum := sha256.Sum256(prog)
	digest := "sha256:" + hex.EncodeToString(sum[:])
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/test/repo/releases" {
			http.NotFound(w, r)
			return
		}
		var releases []map[string]any
		if r.URL.Query().Get("page") == "1" {
			for offset := -1; offset >= -100; offset-- {
				tag := relTag(offset)
				releases = append(releases, map[string]any{"tag_name": tag, "assets": []map[string]any{{
					"name": assetForTag(tag), "browser_download_url": srv.URL + "/download", "size": len(prog), "digest": digest,
				}}})
			}
		} else if r.URL.Query().Get("page") == "2" {
			tag := "v1"
			releases = append(releases, map[string]any{"tag_name": tag, "body": "page-two-sentinel", "assets": []map[string]any{{
				"name": assetForTag(tag), "browser_download_url": srv.URL + "/older", "size": len(prog), "digest": digest,
			}}})
		}
		json.NewEncoder(w).Encode(releases)
	}))
	defer srv.Close()
	old := updateAPI
	updateAPI = srv.URL
	defer func() { updateAPI = old }()

	h := newTestHub(t, newFakeSite(100))
	defer h.Close()
	h.primary.mu.Lock()
	h.primary.cfg.UpdateRepo = "test/repo"
	h.primary.mu.Unlock()

	got, err := h.primary.ListPreviousReleases()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 101 {
		t.Fatalf("expected 101 compatible older releases across pages, got %d", len(got))
	}
	for _, item := range got {
		if item.Tag == "v1" && item.Notes == "page-two-sentinel" && item.ExeURL == srv.URL+"/older" {
			return
		}
	}
	t.Fatal("release sentinel from page 2 was not found")
}

func TestInstallSelectedReleaseDisablesAutoUpdate(t *testing.T) {
	prog:=fakeProgram()
	sum:=sha256.Sum256(prog)
	srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Write(prog)}))
	defer srv.Close()
	old:=updateStrict;updateStrict=false;defer func(){updateStrict=old}()
	h:=newTestHub(t,newFakeSite(100));defer h.Close()
	h.mu.Lock()
	h.releaseOptions=[]UpdateInfo{{Version:"96",Tag:"v96",ExeURL:srv.URL+"/download",Digest:hex.EncodeToString(sum[:]),Size:int64(len(prog))}}
	h.releaseIndex=0
	h.mu.Unlock()
	got:=make(chan string,1)
	h.InstallSelectedRelease(func(p string)error{got<-p;return nil})
	if h.cfg().AutoUpdate { t.Fatal("automatic updating remained enabled after selecting a downgrade") }
	waitFor(t,5*time.Second,"downgrade installer handoff",func()bool{return len(got)==1})
	if b,err:=os.ReadFile(<-got);err!=nil||len(b)!=len(prog){t.Fatal("downgrade installer did not receive the verified release")}
}

func TestAllowedUpdateHost(t *testing.T) {
	for _, host := range []string{
		"https://github.com/crysticatt/Triangulet-Plus/releases/download/v61/TrianguletPlus-v61.exe",
		"https://release-assets.githubusercontent.com/file",
		"https://objects.githubusercontent.com/file",
	} {
		if !allowedUpdateHost(host) {
			t.Errorf("expected GitHub asset host to be allowed: %s", host)
		}
	}
	for _, host := range []string{"http://github.com/file", "https://example.com/file"} {
		if allowedUpdateHost(host) {
			t.Errorf("unexpected update host allowed: %s", host)
		}
	}
}

func TestUpdateCheckAndDownload(t *testing.T) {
	prog := fakeProgram()
	sum := sha256.Sum256(prog)
	good := "sha256:" + hex.EncodeToString(sum[:])
	digest := good
	tag := relTag(1)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases/latest"):
			json.NewEncoder(w).Encode(map[string]any{"tag_name": tag, "body": "notes", "assets": []map[string]any{
				
				{"name": assetForTag(tag), "browser_download_url": srv.URL + "/dl/prog", "size": len(prog), "digest": digest},
			}})
		case r.URL.Path == "/dl/prog":
			w.Write(prog)
		}
	}))
	defer srv.Close()
	oldAPI, oldStrict := updateAPI, updateStrict
	updateAPI, updateStrict = srv.URL, false
	defer func() { updateAPI, updateStrict = oldAPI, oldStrict }()

	h := newTestHub(t, newFakeSite(100))
	defer h.Close()
	info, err := h.primary.CheckUpdate()
	if err != nil || info == nil || info.Version != relVer(1) || !strings.HasSuffix(info.ExeURL, "/dl/prog") {
		t.Fatalf("check: %+v %v", info, err)
	}
	dest := filepath.Join(t.TempDir(), "new")
	if err := h.primary.DownloadUpdate(info, dest); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(dest); st == nil || st.Size() != int64(len(prog)) {
		t.Fatal("file not saved")
	}
	// wrong checksum is refused
	info.Digest = strings.Repeat("0", 64)
	if err := h.primary.DownloadUpdate(info, filepath.Join(t.TempDir(), "x")); err == nil {
		t.Fatal("bad checksum accepted")
	}
	// the same version is not an update
	tag = relTag(0)
	if i, _ := h.primary.CheckUpdate(); i != nil {
		t.Fatal("same version offered")
	}
	// downloads from non-GitHub hosts are refused in strict mode
	updateStrict = true
	if _, err := h.primary.fetchLimited(srv.URL+"/dl/prog", 1<<20); err == nil {
		t.Fatal("non-GitHub host allowed")
	}
}

func TestInstallUpdateFlow(t *testing.T) {
	prog := fakeProgram()
	sum := sha256.Sum256(prog)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(prog) }))
	defer srv.Close()
	old := updateStrict
	updateStrict = false
	defer func() { updateStrict = old }()
	h := newTestHub(t, newFakeSite(100))
	defer h.Close()
	h.mu.Lock()
	h.upd = &UpdateInfo{Version: relVer(1), ExeURL: srv.URL + "/p", Digest: hex.EncodeToString(sum[:])}
	h.mu.Unlock()
	got := make(chan string, 1)
	h.InstallUpdate(func(p string) error { got <- p; return nil })
	waitFor(t, 5*time.Second, "apply", func() bool { return len(got) == 1 })
	if b, err := os.ReadFile(<-got); err != nil || len(b) != len(prog) {
		t.Fatal("apply did not receive the file")
	}
}
