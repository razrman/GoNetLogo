package midi

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path"
	"strings"
)

// GONETLOGO_MIDI_ALLOWED_HOSTS is a comma-separated host list for
// development. An entry is "host" or "host:port". It does not turn on
// plain HTTP for a remote host, and it does not lift the /assets/ path
// rule. The public site leaves it empty.

const assetsPrefix = "/assets/"

type hostEntry struct {
	host     string
	port     string
	withPort bool
}

type fetchPolicy struct {
	base  *url.URL
	extra []hostEntry
}

func currentPolicy() fetchPolicy {
	return makePolicy(Base(), os.Getenv("GONETLOGO_MIDI_ALLOWED_HOSTS"))
}

func makePolicy(baseRaw, extra string) fetchPolicy {
	p := fetchPolicy{}
	if u, err := url.Parse(strings.TrimSpace(baseRaw)); err == nil && u.Host != "" && u.Scheme != "" {
		p.base = u
	}
	for _, part := range strings.Split(extra, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		p.extra = append(p.extra, parseHostEntry(part))
	}
	return p
}

func parseHostEntry(s string) hostEntry {
	if h, p, err := net.SplitHostPort(s); err == nil {
		return hostEntry{host: strings.ToLower(h), port: p, withPort: true}
	}
	return hostEntry{host: strings.ToLower(s)}
}

// allowURL reports whether the server may fetch raw. The scheme and host
// must be the MIDI base (https://app.sapienexmachina.si by default) or a
// host in GONETLOGO_MIDI_ALLOWED_HOSTS. The path must stay under /assets/.
// Plain HTTP is refused unless the host is localhost.
func allowURL(raw string, p fetchPolicy) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" || u.Opaque != "" {
		return fmt.Errorf("midi: refusing %q", raw)
	}
	if u.User != nil {
		return fmt.Errorf("midi: refusing credentials in %q", raw)
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "https":
	case "http":
		if !localhostHost(u.Hostname()) {
			return fmt.Errorf("midi: refusing plain http for %s", u.Host)
		}
	default:
		return fmt.Errorf("midi: refusing scheme %s", scheme)
	}
	if !hostAllowed(u, p) {
		return fmt.Errorf("midi: refusing host %s", u.Host)
	}
	if !pathUnderAssets(u) {
		return fmt.Errorf("midi: refusing path %s", u.Path)
	}
	return nil
}

func localhostHost(host string) bool {
	h := strings.ToLower(strings.Trim(host, "[]"))
	return h == "localhost" || h == "127.0.0.1" || h == "::1"
}

func hostAllowed(u *url.URL, p fetchPolicy) bool {
	host := strings.ToLower(u.Hostname())
	port := effectivePort(u)
	if p.base != nil && host == strings.ToLower(p.base.Hostname()) && port == effectivePort(p.base) {
		baseScheme := strings.ToLower(p.base.Scheme)
		if strings.ToLower(u.Scheme) == baseScheme {
			return true
		}
	}
	for _, e := range p.extra {
		if host != e.host {
			continue
		}
		if !e.withPort || port == e.port {
			return true
		}
	}
	return false
}

func effectivePort(u *url.URL) string {
	if u == nil {
		return ""
	}
	if p := u.Port(); p != "" {
		return p
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return "443"
	case "http":
		return "80"
	default:
		return ""
	}
}

func pathUnderAssets(u *url.URL) bool {
	raw := strings.ToLower(u.EscapedPath())
	if strings.Contains(raw, `\`) || strings.Contains(u.Path, `\`) {
		return false
	}
	if strings.Contains(raw, "..") || strings.Contains(raw, "%2e%2e") || strings.Contains(raw, "%2e.") || strings.Contains(raw, ".%2e") {
		return false
	}
	p := path.Clean("/" + strings.TrimLeft(u.Path, "/"))
	return p == "/assets" || strings.HasPrefix(p, assetsPrefix)
}
