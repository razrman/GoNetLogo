package midi

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"gonetlogo/pkg/nl/ext"
	"gonetlogo/pkg/nl/ext/sound"
)

// DefaultBase is the landing-site CDN prefix. Each Pianoroll and PianorollV2 group is
// midi/<slug> under that prefix. A trailing slash is part of the prefix.
const DefaultBase = "https://app.sapienexmachina.si/assets/"

const maxFetch = 16 << 20

// midiGroups is the built-in folder menu, in menu order. The first
// entry is the default. The live menu is assets/midi/manifest.json.
// label is the chooser text. slug is the directory under assets/midi/.
var midiGroups = []struct {
	label string
	slug  string
}{
	{"fox trot", "foxtrot"},
	{"jazz", "jazz"},
	{"ragtime", "ragtime"},
	{"blues", "blues"},
	{"Joplin", "joplin"},
	{"unclassified", "unclassified"},
}

// fallbackFiles is a short list used when a group's manifest.json cannot
// be fetched. The full lists live in assets/midi/<slug>/manifest.json
// and on the CDN. The bucket has no public listing.
var fallbackFiles = map[string][]string{
	"midi/foxtrot": {
		"Dardanella - R23-8.mid",
		"A Little Bit Bad (1926) - R89-2.mid",
	},
	"midi/jazz": {
		"'Taint Nobody's Biz-ness If I Do - Fats Waller roll.mid",
		"Carolina Shout - James P. Johnson.mid",
	},
	"midi/ragtime": {
		"Dusty.mid",
		"SilverBell_SUP5044_eRollMIDIWexp.mid",
	},
	"midi/blues": {
		"St. Louis Blues - W. C. Handy.mid",
		"Beale Street Blues - W. C. Handy.mid",
	},
	"midi/joplin": {
		"Maple Leaf Rag - Scott Joplin.mid",
		"The Entertainer - Scott Joplin.mid",
	},
	"midi/unclassified": {
		"Anders Enger Jensen - N64 Love (160 BPM D-maj).mid",
		"Irish_medley_#10-1162-10.mid",
	},
}

const fetchTimeout = 20 * time.Second

const groupCacheTTL = 30 * time.Second

// midiGroup is one Pianoroll or PianorollV2 folder. Label is the chooser text.
// Slug is the directory under assets/midi/.
type midiGroup struct {
	Label string
	Slug  string
}

func builtinGroups() []midiGroup {
	out := make([]midiGroup, len(midiGroups))
	for i, g := range midiGroups {
		out[i] = midiGroup{Label: g.label, Slug: g.slug}
	}
	return out
}

var (
	groupMu        sync.Mutex
	groupCacheBase string
	groupCacheAt   time.Time
	groupCacheRows []midiGroup
)

func resetGroupCache() {
	groupMu.Lock()
	groupCacheBase = ""
	groupCacheAt = time.Time{}
	groupCacheRows = nil
	groupMu.Unlock()
}

// knownGroups is the last successful group list for the current base,
// or the built-in six when nothing has been fetched. It does not fetch,
// so file URL tests stay offline.
func knownGroups() []midiGroup {
	base := Base()
	groupMu.Lock()
	defer groupMu.Unlock()
	if groupCacheRows != nil && groupCacheBase == base && time.Since(groupCacheAt) < groupCacheTTL {
		return append([]midiGroup(nil), groupCacheRows...)
	}
	return builtinGroups()
}

// Groups is the folder menu. It fetches <base>midi/manifest.json.
// A missing manifest, or any other fetch or parse failure, returns the
// built-in six groups. Order is menu order. The first group is the default.
func Groups() []midiGroup {
	return groupsAt(Base(), currentPolicy())
}

func groupsAt(base string, p fetchPolicy) []midiGroup {
	base = withSlash(base)
	groupMu.Lock()
	if groupCacheRows != nil && groupCacheBase == base && time.Since(groupCacheAt) < groupCacheTTL {
		rows := append([]midiGroup(nil), groupCacheRows...)
		groupMu.Unlock()
		return rows
	}
	groupMu.Unlock()
	rows, err := fetchGroups(base+"midi/manifest.json", p)
	if err != nil || len(rows) == 0 {
		return builtinGroups()
	}
	groupMu.Lock()
	groupCacheBase = base
	groupCacheAt = time.Now()
	groupCacheRows = append([]midiGroup(nil), rows...)
	groupMu.Unlock()
	return rows
}

func fetchGroups(rawURL string, p fetchPolicy) ([]midiGroup, error) {
	body, err := httpGet(rawURL, 1<<20, p)
	if err != nil {
		return nil, err
	}
	return parseGroups(body)
}

func parseGroups(body []byte) ([]midiGroup, error) {
	var doc struct {
		Groups []struct {
			Slug  string `json:"slug"`
			Label string `json:"label"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(body, &doc); err != nil || doc.Groups == nil {
		return nil, fmt.Errorf("midi groups manifest is not a group list")
	}
	out := make([]midiGroup, 0, len(doc.Groups))
	seenSlug := map[string]bool{}
	seenLabel := map[string]bool{}
	for _, g := range doc.Groups {
		slug := strings.TrimSpace(g.Slug)
		label := strings.TrimSpace(g.Label)
		if !validGroupSlug(slug) || !validGroupLabel(label) {
			return nil, fmt.Errorf("midi groups manifest has a bad group")
		}
		slugKey := strings.ToLower(slug)
		labelKey := strings.ToLower(label)
		if seenSlug[slugKey] || seenLabel[labelKey] {
			return nil, fmt.Errorf("midi groups manifest repeats a group")
		}
		seenSlug[slugKey] = true
		seenLabel[labelKey] = true
		out = append(out, midiGroup{Label: label, Slug: slug})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("midi groups manifest is empty")
	}
	return out, nil
}

func validGroupSlug(s string) bool {
	if s == "" || s == "." || s == ".." || len(s) > 80 {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
		default:
			return false
		}
	}
	return true
}

func validGroupLabel(s string) bool {
	if s == "" || len(s) > 80 || strings.Contains(s, "/") || strings.Contains(s, "\\") || strings.Contains(s, "..") {
		return false
	}
	for _, r := range s {
		if r < 32 || r == 127 {
			return false
		}
	}
	return true
}

// Base is GONETLOGO_MIDI_BASE, then VITE_MIDI_BASE, then DefaultBase.
// VITE_MIDI_BASE is the same variable the web UI reads, so one setting
// covers a dev server and a dev build. A trailing slash is added.
func Base() string {
	for _, key := range []string{"GONETLOGO_MIDI_BASE", "VITE_MIDI_BASE"} {
		raw := strings.TrimSpace(os.Getenv(key))
		if raw != "" {
			return withSlash(raw)
		}
	}
	return DefaultBase
}

func withSlash(s string) string {
	if strings.HasSuffix(s, "/") {
		return s
	}
	return s + "/"
}

// FileURL joins the base, a group, and a file name. The group may be a
// chooser label ("fox trot", "Joplin"), a slug, or midi/<slug>. Each
// path segment is encoded, so the slash in midi/<slug> stays a slash,
// and spaces, '#', ']', and apostrophes in the file name are
// percent-encoded. An http or https name is returned unchanged.
func FileURL(folder, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("midi:file-url expected a file name")
	}
	if strings.Contains(name, "://") {
		if err := allowURL(name, currentPolicy()); err != nil {
			return "", err
		}
		return name, nil
	}
	return joinFileURL(Base(), folder, name)
}

func joinFileURL(base, folder, name string) (string, error) {
	folder = canonicalFolder(folder)
	if folder == "" {
		return "", fmt.Errorf("midi:file-url expected a folder name")
	}
	return withSlash(base) + escapeSegments(folder) + "/" + url.PathEscape(name), nil
}

// canonicalFolder maps a chooser label, a slug, or midi/<slug> onto
// midi/<slug>. Comparison ignores case. A leading or trailing slash is
// removed. Any other single safe segment is kept, and midi/<segment>
// is kept for a group that is not in the menu yet. "..", a backslash,
// an empty segment, and anything deeper than midi/<slug> are rejected.
func canonicalFolder(folder string) string {
	trimmed := strings.Trim(strings.TrimSpace(folder), "/")
	key := strings.ToLower(trimmed)
	for _, g := range knownGroups() {
		label := strings.ToLower(g.Label)
		slug := strings.ToLower(g.Slug)
		if key == label || key == slug || key == "midi/"+slug {
			return "midi/" + g.Slug
		}
	}
	return cleanFolder(trimmed)
}

// cleanFolder accepts one path segment, or exactly midi/<segment>.
func cleanFolder(folder string) string {
	if folder == "" || strings.Contains(folder, "\\") || strings.Contains(folder, "..") {
		return ""
	}
	parts := strings.Split(folder, "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return ""
		}
	}
	switch len(parts) {
	case 1:
		return parts[0]
	case 2:
		if !strings.EqualFold(parts[0], "midi") {
			return ""
		}
		return "midi/" + parts[1]
	default:
		return ""
	}
}

// escapeSegments percent-encodes each path segment and leaves the
// slashes between them in place.
func escapeSegments(p string) string {
	parts := strings.Split(p, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

// ListFiles returns the file names in a CDN group. folder may be a
// chooser label ("fox trot", "Joplin"), a slug, or midi/<slug>. It
// fetches <base>midi/<slug>/manifest.json. A missing manifest, or any
// other fetch or parse failure, falls back to the short built-in list
// for that group.
func ListFiles(folder string) ([]string, error) {
	return listFilesAt(Base(), folder)
}

func listFilesAt(base, folder string) ([]string, error) {
	return listFilesWith(base, folder, currentPolicy())
}

func listFilesWith(base, folder string, p fetchPolicy) ([]string, error) {
	folder = canonicalFolder(folder)
	if folder == "" {
		return nil, fmt.Errorf("midi:files expected a folder name")
	}
	names, err := fetchManifest(withSlash(base)+escapeSegments(folder)+"/manifest.json", p)
	if err == nil && len(names) > 0 {
		return names, nil
	}
	if fb, ok := fallbackFiles[folder]; ok {
		return append([]string(nil), fb...), nil
	}
	if err != nil {
		return nil, fmt.Errorf("midi:files: %s", err.Error())
	}
	return nil, fmt.Errorf("midi:files found no files in %s", folder)
}

func fetchManifest(rawURL string, p fetchPolicy) ([]string, error) {
	body, err := httpGet(rawURL, 1<<20, p)
	if err != nil {
		return nil, err
	}
	return parseManifest(body)
}

func parseManifest(body []byte) ([]string, error) {
	var wrapped struct {
		Files []string `json:"files"`
	}
	if err := json.Unmarshal(body, &wrapped); err == nil && wrapped.Files != nil {
		return cleanNames(wrapped.Files)
	}
	var bare []string
	if err := json.Unmarshal(body, &bare); err != nil {
		return nil, fmt.Errorf("manifest is not a list of file names")
	}
	return cleanNames(bare)
}

func cleanNames(in []string) ([]string, error) {
	out := make([]string, 0, len(in))
	for _, name := range in {
		name = strings.TrimSpace(name)
		if name == "" || strings.Contains(name, "/") || strings.Contains(name, "\\") || strings.Contains(name, "..") {
			return nil, fmt.Errorf("manifest has a bad file name %q", name)
		}
		out = append(out, name)
	}
	return out, nil
}

func httpGet(rawURL string, limit int, p fetchPolicy) ([]byte, error) {
	if err := allowURL(rawURL, p); err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "GoNetLogo")
	client := &http.Client{
		Timeout: fetchTimeout,
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("midi: too many redirects")
			}
			if err := allowURL(r.URL.String(), p); err != nil {
				return fmt.Errorf("midi: redirect: %w", err)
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
		return nil, fetchStatusError(rawURL, res.StatusCode, res.Status)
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

// fetchStatusError turns a missing object into a name the model can show.
// A 403 from this CDN means the key is not there, which is what a folder
// and file mismatch looks like.
func fetchStatusError(rawURL string, code int, status string) error {
	if code == http.StatusNotFound || code == http.StatusForbidden {
		if folder, name, ok := cdnObject(rawURL); ok {
			return fmt.Errorf("file not found on CDN: %s/%s", folder, name)
		}
	}
	return fmt.Errorf("%s returned %s", rawURL, status)
}

func cdnObject(rawURL string) (folder, name string, ok bool) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", "", false
	}
	p := path.Clean("/" + strings.TrimLeft(u.Path, "/"))
	rest := strings.TrimPrefix(p, assetsPrefix)
	if rest == p {
		return "", "", false
	}
	i := strings.LastIndexByte(rest, '/')
	if i <= 0 || i >= len(rest)-1 {
		return "", "", false
	}
	return rest[:i], rest[i+1:], true
}

// readSource loads MIDI bytes from an allowed URL or a bundled resource.
// File paths are refused: anyone who can run a model on the public site
// would otherwise be able to read the server's disk.
func readSource(ctx ext.Context, src string) ([]byte, error) {
	src = strings.TrimSpace(src)
	if src == "" {
		return nil, fmt.Errorf("midi:load expected a URL or a resource name")
	}
	if strings.Contains(src, "://") {
		body, err := httpGet(src, maxFetch, currentPolicy())
		if err != nil {
			return nil, fmt.Errorf("midi:load: %s", err.Error())
		}
		return body, nil
	}
	if strings.ContainsAny(src, `/\`) || strings.Contains(src, "..") {
		return nil, fmt.Errorf("midi:load: refusing file path %q", src)
	}
	if ctx == nil {
		return nil, fmt.Errorf("midi:load: no resource named %q", src)
	}
	s, ok := ctx.Resource(src)
	if !ok {
		return nil, fmt.Errorf("midi:load: no resource named %q", src)
	}
	b, err := midiBytes(s)
	if err != nil {
		return nil, fmt.Errorf("midi:load: resource %q: %s", src, err.Error())
	}
	return b, nil
}

func midiBytes(s string) ([]byte, error) {
	if strings.HasPrefix(s, "MThd") {
		return []byte(s), nil
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || !strings.HasPrefix(string(b), "MThd") {
		return nil, fmt.Errorf("not a MIDI file")
	}
	return b, nil
}

// ProgramName is the General MIDI name for a program. Channel 9 is the
// drum kit, which the model plays with sound:play-drum.
func ProgramName(channel, program int) string {
	if channel == 9 {
		return "STANDARD DRUM KIT"
	}
	names := sound.InstrumentNames()
	if program < 0 || program >= len(names) {
		return names[0]
	}
	return names[program]
}
