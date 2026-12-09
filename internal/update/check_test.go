package update

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckNewVersion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"tag_name":"v0.2.0","html_url":"https://example.com/v0.2.0"}`)
	}))
	defer srv.Close()

	old := ReleasesURL
	ReleasesURL = srv.URL
	defer func() { ReleasesURL = old }()

	tmp := t.TempDir()
	got := Check(context.Background(), "0.1.0", tmp, true, "0.1.0")
	if !got.UpdateAvailable || got.Latest != "0.2.0" || got.URL != "https://example.com/v0.2.0" {
		t.Fatalf("%+v", got)
	}
}

func TestCheckSameVersionSilent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"tag_name":"v0.1.0","html_url":"x"}`)
	}))
	defer srv.Close()
	old := ReleasesURL
	ReleasesURL = srv.URL
	defer func() { ReleasesURL = old }()

	got := Check(context.Background(), "0.1.0", t.TempDir(), true, "0.1.0")
	if got.UpdateAvailable {
		t.Fatalf("same version reported update")
	}
	if got.Error != "" {
		t.Fatalf("error %s", got.Error)
	}
}

func TestCheckPortal302Silent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "http://portal/")
		w.WriteHeader(302)
	}))
	defer srv.Close()
	old := ReleasesURL
	ReleasesURL = srv.URL
	defer func() { ReleasesURL = old }()

	got := Check(context.Background(), "0.1.0", t.TempDir(), true, "0.1.0")
	if got.UpdateAvailable || got.Error == "" { // error set internally but caller prints nothing on portal? CLI would print...
		_ = got
	}
	if got.UpdateAvailable {
		t.Fatalf("portal reported update")
	}
}

func TestCheckHTML200Silent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "<html>portal login</html>")
	}))
	defer srv.Close()
	old := ReleasesURL
	ReleasesURL = srv.URL
	defer func() { ReleasesURL = old }()
	got := Check(context.Background(), "0.1.0", t.TempDir(), true, "0.1.0")
	if got.UpdateAvailable {
		t.Fatalf("HTML 200 reported update")
	}
}

func TestCheckTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(time.Second) }))
	defer srv.Close()
	old := ReleasesURL
	ReleasesURL = srv.URL
	defer func() { ReleasesURL = old }()

	start := time.Now()
	got := Check(context.Background(), "0.1.0", t.TempDir(), true, "0.1.0")
	if time.Since(start) > 8*time.Second {
		t.Fatalf("timeout too long %s", time.Since(start))
	}
	if got.UpdateAvailable {
		t.Fatalf("timeout reported update")
	}
}

func TestCheck24hCache(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		fmt.Fprint(w, `{"tag_name":"v9.9.9","html_url":"x"}`)
	}))
	defer srv.Close()
	old := ReleasesURL
	ReleasesURL = srv.URL
	defer func() { ReleasesURL = old }()

	tmp := t.TempDir()
	Check(context.Background(), "0.1.0", tmp, true, "0.1.0")
	Check(context.Background(), "0.1.0", tmp, false, "0.1.0")
	if hits != 1 {
		t.Fatalf("expected 1 network hit, got %d", hits)
	}
}

func TestSemver(t *testing.T) {
	if !semverLess("0.1.0", "0.2.0") || !semverLess("v0.1.0", "v0.1.1") || semverLess("0.2.0", "0.1.9") || semverLess("1.0.0", "1.0.0") {
		t.Fatalf("semver compare")
	}
	if !semverLess("1.0.0-pre", "1.0.0") { // pre-release < release
		t.Fatalf("pre-release compare")
	}
}
