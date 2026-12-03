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
	"time"

	"gonetlogo/pkg/nl/ext"
	"gonetlogo/pkg/nl/ext/sound"
)

// DefaultBase is the landing-site CDN prefix. Each Pianoroll group is
// midi/<slug> under that prefix. A trailing slash is part of the prefix.
const DefaultBase = "https://app.sapienexmachina.si/assets/"

const maxFetch = 16 << 20

// midiGroups is the folder menu, in the order the model shows it.
// label is the chooser text. slug is the directory under assets/midi/.
var midiGroups = []struct {
	label string
	slug  string
}{
	{"fox trot", "foxtrot"},
	{"jazz", "jazz"},
	{"ragtime", "ragtime"},
	{"blues", "blues"},
	{"joplin", "joplin"},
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
	for _, g := range midiGroups {
		if key == g.label || key == g.slug || key == "midi/"+g.slug {
			return "midi/" + g.slug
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
