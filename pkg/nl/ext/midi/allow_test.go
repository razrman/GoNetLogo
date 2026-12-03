package midi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAllowURLAcceptsCDNAndRefusesTheRest(t *testing.T) {
	p := makePolicy(DefaultBase, "")
	if err := allowURL(DefaultBase+"midi/foxtrot/Dusty.mid", p); err != nil {
		t.Fatalf("CDN file: %v", err)
	}
	if err := allowURL("https://app.sapienexmachina.si:443/assets/midi/jazz/Dusty.mid", p); err != nil {
		t.Fatalf("explicit 443: %v", err)
	}
	refused := []string{
		"http://169.254.169.254/latest/meta-data",
		"https://169.254.169.254/latest/meta-data",
		"http://169.254.169.254/assets/latest",
		"https://169.254.169.254/assets/latest",
		"http://10.0.0.5/assets/x.mid",
		"https://10.0.0.5/assets/x.mid",
		"https://example.com/assets/x.mid",
		"http://app.sapienexmachina.si/assets/x.mid",
		"https://app.sapienexmachina.si/secret.mid",
		"https://app.sapienexmachina.si/assets/../secret",
		"https://app.sapienexmachina.si/assets/%2e%2e/secret",
		"https://app.sapienexmachina.si:8443/assets/x.mid",
		"https://user:pass@app.sapienexmachina.si/assets/x.mid",
		"file:///etc/passwd",
		"http://127.0.0.1/assets/x.mid",
		"http://localhost/assets/x.mid",
	}
	for _, raw := range refused {
		if err := allowURL(raw, p); err == nil {
			t.Errorf("allowed %s", raw)
		}
	}
}

func TestHTTPGetDoesNotDialARefusedHost(t *testing.T) {
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	_, err := httpGet(srv.URL+"/assets/x.mid", 1024, makePolicy(DefaultBase, ""))
	if err == nil {
		t.Fatal("fetched a host that is not on the allowlist")
	}
	if hit {
		t.Fatal("dialed a refused host")
	}
}

func TestRedirectOffHostIsRefused(t *testing.T) {
	hit := false
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
		_, _ = w.Write([]byte("metadata"))
	}))
	defer evil.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, evil.URL+"/latest/meta-data", http.StatusFound)
	}))
	defer good.Close()
	p := makePolicy(DefaultBase, good.Listener.Addr().String())
	start := time.Now()
	_, err := httpGet(good.URL+"/assets/roll.mid", maxFetch, p)
	if err == nil || !strings.Contains(err.Error(), "refusing") {
		t.Fatalf("redirect err %v", err)
	}
	if hit {
		t.Fatal("followed a redirect off the allowlist")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("redirect check waited on the network")
	}

	meta := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data", http.StatusFound)
	}))
	defer meta.Close()
	p = makePolicy(DefaultBase, meta.Listener.Addr().String())
	_, err = httpGet(meta.URL+"/assets/roll.mid", maxFetch, p)
	if err == nil || !strings.Contains(err.Error(), "169.254.169.254") && !strings.Contains(err.Error(), "refusing") {
		t.Fatalf("metadata redirect err %v", err)
	}
}

func TestRedirectOnHostUnderAssetsIsFollowed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/from.mid":
			http.Redirect(w, r, "/assets/to.mid", http.StatusFound)
		case "/assets/to.mid":
			_, _ = w.Write([]byte("MThd"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	p := makePolicy(DefaultBase, srv.Listener.Addr().String())
	body, err := httpGet(srv.URL+"/assets/from.mid", maxFetch, p)
	if err != nil || string(body) != "MThd" {
		t.Fatalf("same-host redirect: %q %v", body, err)
	}
}

func TestAllowedHostStillRefusesPlainHTTP(t *testing.T) {
	p := makePolicy(DefaultBase, "files.example")
	if err := allowURL("http://files.example/assets/x.mid", p); err == nil {
		t.Fatal("plain http to a remote allowlist host")
	}
	if err := allowURL("https://files.example/assets/x.mid", p); err != nil {
		t.Fatal(err)
	}
	if err := allowURL("https://files.example/secret", p); err == nil {
		t.Fatal("allowlist host lifted the /assets/ rule")
	}
}

func TestCDNMissingFileNamesTheFolder(t *testing.T) {
	for _, code := range []int{http.StatusForbidden, http.StatusNotFound} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(code)
		}))
		p := makePolicy(DefaultBase, srv.Listener.Addr().String())
		_, err := httpGet(srv.URL+"/assets/midi/foxtrot/Dusty.mid", 1024, p)
		srv.Close()
		if err == nil || err.Error() != "file not found on CDN: midi/foxtrot/Dusty.mid" {
			t.Fatalf("status %d: %v", code, err)
		}
	}
}

func TestReadSourceRefusesFilePaths(t *testing.T) {
	for _, src := range []string{"/etc/passwd", "../../secret.mid", `C:\Windows\win.ini`, "foo/bar.mid"} {
		if _, err := readSource(nil, src); err == nil || !strings.Contains(err.Error(), "refusing file path") {
			t.Errorf("%q: %v", src, err)
		}
	}
}
