package session

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// DefaultModelsCDN is the landing-site prefix. Model files are
// models/<relative path> under it, and the catalog is
// models/manifest.json. A trailing slash is part of the prefix.
const DefaultModelsCDN = "https://app.sapienexmachina.si/assets/"

const (
	modelCatalogTTL   = 30 * time.Second
	modelCDNTimeout   = 20 * time.Second
	modelManifestMax  = 4 << 20
	modelCDNHashBytes = 32
)

// modelsCDNConfig is GONETLOGO_MODELS_CDN.
// off, false, 0, no, local, and disabled keep the image's files.
// on, true, 1, and yes use DefaultModelsCDN.
// An http or https URL uses that prefix.
// When the variable is unset, production mode (GONETLOGO_PRODUCTION)
// uses DefaultModelsCDN and every other process uses the image files,
// so local dev and modelcheck stay on disk.
type modelsCDNConfig struct {
	enabled bool
	base    string
}

func modelsCDNConfigFrom(getenv func(string) string) modelsCDNConfig {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	raw := strings.TrimSpace(getenv("GONETLOGO_MODELS_CDN"))
	switch strings.ToLower(raw) {
	case "off", "false", "0", "no", "local", "disabled":
		return modelsCDNConfig{}
	case "on", "true", "1", "yes":
		return modelsCDNConfig{enabled: true, base: DefaultModelsCDN}
	}
	if strings.Contains(raw, "://") {
		return modelsCDNConfig{enabled: true, base: withSlash(raw)}
	}
	if raw == "" && productionEnv(getenv("GONETLOGO_PRODUCTION")) {
		return modelsCDNConfig{enabled: true, base: DefaultModelsCDN}
	}
	return modelsCDNConfig{}
}

func productionEnv(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func withSlash(s string) string {
	if strings.HasSuffix(s, "/") {
		return s
	}
	return s + "/"
}

// ModelsCDNSummary is the startup log value: "off" or the base URL.
func ModelsCDNSummary() string {
	cfg := modelsCDNConfigFrom(os.Getenv)
	if !cfg.enabled {
		return "off"
	}
	return cfg.base
}

type modelCDNFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type modelCatalog struct {
	Version string
	Files   []modelCDNFile
	byPath  map[string]modelCDNFile
}

type catalogSlot struct {
	base   string
	at     time.Time
	cat    *modelCatalog
	failed bool
}

var (
	catalogMu  sync.Mutex
	catalogs   catalogSlot
	cdnFailLog sync.Once
)

func resetModelsCDNCache() {
	catalogMu.Lock()
	catalogs = catalogSlot{}
	cdnFailLog = sync.Once{}
	catalogMu.Unlock()
}

func activeCatalog() (*modelCatalog, bool) {
	cfg := modelsCDNConfigFrom(os.Getenv)
	if !cfg.enabled {
		return nil, false
	}
	now := time.Now()
	catalogMu.Lock()
	if catalogs.base == cfg.base && now.Sub(catalogs.at) < modelCatalogTTL && !catalogs.at.IsZero() {
		cat := catalogs.cat
		failed := catalogs.failed
		catalogMu.Unlock()
		if failed || cat == nil {
			return nil, false
		}
		return cat, true
	}
	catalogMu.Unlock()

	cat, err := fetchCatalog(cfg)
	catalogMu.Lock()
	defer catalogMu.Unlock()
	catalogs = catalogSlot{base: cfg.base, at: time.Now()}
	if err != nil {
		catalogs.failed = true
		cdnFailLog.Do(func() {
			slog.Warn("model catalog CDN unavailable; using files from the image", "base", cfg.base, "err", err)
		})
		return nil, false
	}
	catalogs.cat = cat
	slog.Info("model catalog", "base", cfg.base, "version", cat.Version, "files", len(cat.Files))
	return cat, true
}

func fetchCatalog(cfg modelsCDNConfig) (*modelCatalog, error) {
	raw := cfg.base + "models/manifest.json"
	body, err := modelHTTPGet(raw, cfg.base, modelManifestMax)
	if err != nil {
		return nil, err
	}
	return parseModelCatalog(body)
}

func parseModelCatalog(body []byte) (*modelCatalog, error) {
	var doc struct {
		Version string         `json:"version"`
		Files   []modelCDNFile `json:"files"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("model manifest is not JSON")
	}
	if doc.Files == nil {
		return nil, fmt.Errorf("model manifest has no files list")
	}
	cat := &modelCatalog{
		Version: strings.TrimSpace(doc.Version),
		Files:   make([]modelCDNFile, 0, len(doc.Files)),
		byPath:  make(map[string]modelCDNFile, len(doc.Files)),
	}
	for _, file := range doc.Files {
		file.Path = strings.Trim(strings.ReplaceAll(strings.TrimSpace(file.Path), "\\", "/"), "/")
		if err := rejectModelPath(file.Path); err != nil {
			return nil, fmt.Errorf("model manifest path %q", file.Path)
		}
		sum := strings.ToLower(strings.TrimSpace(file.SHA256))
		if !validSHA256(sum) {
			return nil, fmt.Errorf("model manifest hash for %s", file.Path)
		}
		if file.Size < 0 {
			return nil, fmt.Errorf("model manifest size for %s", file.Path)
		}
		if _, ok := cat.byPath[file.Path]; ok {
			return nil, fmt.Errorf("model manifest repeats %s", file.Path)
		}
		file.SHA256 = sum
		cat.Files = append(cat.Files, file)
		cat.byPath[file.Path] = file
	}
	return cat, nil
}

func validSHA256(s string) bool {
	if len(s) != modelCDNHashBytes*2 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

// listFolderFromCDN lists one folder from the CDN catalog.
// ok is false when the CDN is off or the catalog could not be fetched,
// and the caller reads the image. A bad folder inside a live catalog
// is an error, so a missing CDN folder does not reappear from the image.
func listFolderFromCDN(rel string) (LibraryListing, bool, error) {
	cat, ok := activeCatalog()
	if !ok {
		return LibraryListing{}, false, nil
	}
	listing, err := listCatalogFolder(cat, rel)
	return listing, true, err
}

func listCatalogFolder(cat *modelCatalog, rel string) (LibraryListing, error) {
	prefix := ""
	if rel != "" {
		prefix = rel + "/"
	}
	seenDir := map[string]bool{}
	var entries []LibraryEntry
	found := rel == ""
	for _, file := range cat.Files {
		rest := file.Path
		if prefix != "" {
			if !strings.HasPrefix(rest, prefix) {
				continue
			}
			found = true
			rest = strings.TrimPrefix(rest, prefix)
		} else {
			found = true
		}
		if rest == "" {
			continue
		}
		name := rest
		dir := false
		if i := strings.IndexByte(rest, '/'); i >= 0 {
			name = rest[:i]
			dir = true
		}
		if name == "" || strings.HasPrefix(name, ".") {
			continue
		}
		itemPath := name
		if rel != "" {
			itemPath = rel + "/" + name
		}
		if dir {
			if seenDir[name] {
				continue
			}
			seenDir[name] = true
			entries = append(entries, LibraryEntry{Name: name, Path: itemPath, Directory: true})
			continue
		}
		if !isLibraryModel(name) {
			continue
		}
		entries = append(entries, LibraryEntry{Name: name, Path: itemPath, Directory: false})
	}
	if !found {
		return LibraryListing{}, fmt.Errorf("unknown model folder %q", rel)
	}
	sort.Slice(entries, func(i, j int) bool {
		if ri, rj := folderRank(rel, entries[i]), folderRank(rel, entries[j]); ri != rj {
			return ri < rj
		}
		if entries[i].Directory != entries[j].Directory {
			return entries[i].Directory
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	listing := LibraryListing{Path: rel, Entries: entries, Available: true}
	if rel != "" {
		parent := path.Dir(rel)
		if parent == "." {
			parent = ""
		}
		listing.Parent = &parent
	}
	return listing, nil
}

// readModelFromCDN returns the model text when the CDN catalog lists
// path and the bytes can be fetched. ok is false to use the image copy.
// staged is the absolute file written for includes and companion reads.
func readModelFromCDN(rel string) (name, content, staged string, ok bool) {
	rel = strings.Trim(strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/"), "/")
	if err := rejectModelPath(rel); err != nil || !isLibraryModel(rel) {
		return "", "", "", false
	}
	cat, on := activeCatalog()
	if !on {
		return "", "", "", false
	}
	file, listed := cat.byPath[rel]
	if !listed {
		return "", "", "", false
	}
	body, err := fetchCatalogFile(cat, file, maxModelBytes)
	if err != nil {
		slog.Warn("model CDN file unavailable; using the image copy", "path", rel, "err", err)
		return "", "", "", false
	}
	staged, err = stageCDNModel(cat, rel, body)
	if err != nil {
		slog.Warn("model CDN stage failed; using the fetched text without companion files", "path", rel, "err", err)
		staged = ""
	}
	return filepath.Base(rel), string(body), staged, true
}

func openImageFromCDN(rel string) (*os.File, bool) {
	rel = strings.Trim(strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/"), "/")
	if err := rejectModelPath(rel); err != nil {
		return nil, false
	}
	cat, on := activeCatalog()
	if !on {
		return nil, false
	}
	file, listed := cat.byPath[rel]
	if !listed {
		return nil, false
	}
	const maxImageBytes = 32 << 20
	body, err := fetchCatalogFile(cat, file, maxImageBytes)
	if err != nil {
		slog.Warn("model image CDN unavailable; using the image copy", "path", rel, "err", err)
		return nil, false
	}
	f, err := cacheAndOpen(rel, body)
	if err != nil {
		return nil, false
	}
	return f, true
}

func fetchCatalogFile(cat *modelCatalog, file modelCDNFile, limit int) ([]byte, error) {
	cfg := modelsCDNConfigFrom(os.Getenv)
	hashed := cfg.base + "models/sha256/" + file.SHA256
	body, err := modelHTTPGet(hashed, cfg.base, limit)
	if err == nil && sha256Hex(body) == file.SHA256 {
		return body, nil
	}
	relURL := cfg.base + "models/" + escapeModelPath(file.Path)
	body, err = modelHTTPGet(relURL, cfg.base, limit)
	if err != nil {
		return nil, err
	}
	if got := sha256Hex(body); got != file.SHA256 {
		return nil, fmt.Errorf("hash mismatch for %s", file.Path)
	}
	return body, nil
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func escapeModelPath(p string) string {
	parts := strings.Split(p, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func stageCDNModel(cat *modelCatalog, rel string, body []byte) (string, error) {
	modelPath, err := cacheWrite(rel, body)
	if err != nil {
		return "", err
	}
	dir := path.Dir(rel)
	var total int
	for _, file := range cat.Files {
		if file.Path == rel || path.Dir(file.Path) != dir {
			continue
		}
		if isLibraryModel(file.Path) {
			continue
		}
		if total >= 64 {
			break
		}
		blob, err := fetchCatalogFile(cat, file, 32<<20)
		if err != nil {
			slog.Warn("model companion CDN unavailable", "path", file.Path, "err", err)
			continue
		}
		if _, err := cacheWrite(file.Path, blob); err != nil {
			continue
		}
		total++
	}
	return modelPath, nil
}

func cacheAndOpen(rel string, body []byte) (*os.File, error) {
	full, err := cacheWrite(rel, body)
	if err != nil {
		return nil, err
	}
	return os.Open(full)
}

func cacheWrite(rel string, body []byte) (string, error) {
	root := filepath.Join(os.TempDir(), "gonetlogo-cdn-models")
	full := filepath.Join(root, filepath.FromSlash(rel))
	if !pathInside(root, full) {
		return "", fmt.Errorf("model cache path escapes")
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
		return "", err
	}
	if err := os.WriteFile(full, body, 0o600); err != nil {
		return "", err
	}
	return full, nil
}

func modelHTTPGet(rawURL, base string, limit int) ([]byte, error) {
	if err := allowModelURL(rawURL, base); err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "GoNetLogo")
	client := &http.Client{
		Timeout: modelCDNTimeout,
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("model CDN: too many redirects")
			}
			if err := allowModelURL(r.URL.String(), base); err != nil {
				return err
			}
			return nil
		},
	}
	res, err := client.Do(req)
	if res != nil && res.Body != nil {
		defer res.Body.Close()
	}
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned %s", rawURL, res.Status)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(body) > limit {
		return nil, fmt.Errorf("%s is larger than %d bytes", rawURL, limit)
	}
	return body, nil
}

// allowModelURL is the server fetch policy for model bytes. The URL must
// stay on the configured CDN host, under that host's models/ prefix.
// Plain HTTP is only for localhost, which is what the tests use.
func allowModelURL(raw, base string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" || u.Opaque != "" || u.User != nil {
		return fmt.Errorf("model CDN: refusing %q", raw)
	}
	b, err := url.Parse(base)
	if err != nil || b.Scheme == "" || b.Host == "" {
		return fmt.Errorf("model CDN: bad base")
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
	case "http":
		if !localhostHost(u.Hostname()) {
			return fmt.Errorf("model CDN: refusing plain http for %s", u.Host)
		}
	default:
		return fmt.Errorf("model CDN: refusing scheme %s", u.Scheme)
	}
	if !strings.EqualFold(u.Hostname(), b.Hostname()) || u.Port() != b.Port() {
		return fmt.Errorf("model CDN: refusing host %s", u.Host)
	}
	prefix := path.Clean("/" + strings.TrimLeft(b.Path, "/"))
	if !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}
	got := path.Clean("/" + strings.TrimLeft(u.Path, "/"))
	want := prefix + "models/"
	if got != strings.TrimRight(want, "/") && !strings.HasPrefix(got, want) {
		return fmt.Errorf("model CDN: refusing path %s", u.Path)
	}
	if strings.Contains(got, "..") {
		return fmt.Errorf("model CDN: refusing path %s", u.Path)
	}
	return nil
}

func localhostHost(host string) bool {
	switch strings.ToLower(host) {
	case "localhost", "127.0.0.1", "::1":
		return true
	default:
		return false
	}
}
