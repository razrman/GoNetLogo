package session

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"gonetlogo/models"
)

// maxModelBytes is the largest model file the server will accept,
// whether the client uploads the text or the file is read from MODELS_DIR.
const maxModelBytes = 8 << 20

// ModelsDir is the only directory the server will read model files from.
// MODELS_DIR overrides discovery. Otherwise the models directory is found
// from the working directory or the executable, including a macOS .app.
// The result is absolute, with symlinks resolved, so a later path check
// compares real locations.
func ModelsDir() (string, error) {
	return models.ModelsRoot()
}

// LibraryEntry is one file or folder in the Open browser.
type LibraryEntry struct {
	Name      string
	Path      string
	Directory bool
}

// LibraryListing is one folder inside ModelsDir.
type LibraryListing struct {
	Path      string
	Parent    *string
	Entries   []LibraryEntry
	Available bool
}

// OpenPath is the default Open folder relative to ModelsDir.
// ok is false when that folder is missing or sits outside the models
// directory. An outside GONETLOGO_MODELS_DIR is ignored by the server.
func OpenPath() (string, bool) {
	root, err := ModelsDir()
	if err != nil {
		return "", false
	}
	open, ok := models.OpenDir()
	if !ok || !pathInside(root, open) {
		return "", false
	}
	rel, err := filepath.Rel(root, open)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	if rel == "." {
		return "", true
	}
	return filepath.ToSlash(rel), true
}

// ListFolder lists model files and subfolders of one directory inside ModelsDir.
// rel is relative. An empty rel lists the models root. A missing models
// directory returns Available false and no error so the client can fall
// back to a local file chooser. owner, when it is a valid id, adds that
// person's My Models folder at the root and lists it at "mine".
func ListFolder(rel, owner string) (LibraryListing, error) {
	rel = strings.TrimSpace(rel)
	rel = strings.Trim(strings.ReplaceAll(rel, "\\", "/"), "/")
	if rel == "." {
		rel = ""
	}
	if rel == ownedFolder {
		return listOwnedFolder(owner)
	}
	root, err := ModelsDir()
	if err != nil {
		return LibraryListing{}, nil
	}
	if rel != "" {
		if err := rejectModelPath(rel); err != nil {
			return LibraryListing{}, err
		}
	}
	full := root
	if rel != "" {
		full = filepath.Join(root, filepath.FromSlash(rel))
	}
	if !pathInside(root, full) {
		return LibraryListing{}, fmt.Errorf("model path escapes the models directory")
	}
	resolved, err := filepath.EvalSymlinks(full)
	if err != nil {
		return LibraryListing{}, fmt.Errorf("unknown model folder %q", rel)
	}
	resolved = filepath.Clean(resolved)
	if !pathInside(root, resolved) {
		return LibraryListing{}, fmt.Errorf("model path escapes the models directory")
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return LibraryListing{}, fmt.Errorf("unknown model folder %q", rel)
	}
	dirEntries, err := os.ReadDir(resolved)
	if err != nil {
		return LibraryListing{}, fmt.Errorf("unknown model folder %q", rel)
	}
	var entries []LibraryEntry
	for _, entry := range dirEntries {
		name := entry.Name()
		if name == "" || strings.HasPrefix(name, ".") {
			continue
		}
		if rel == "" && name == ownedFolder {
			continue
		}
		target := filepath.Join(resolved, name)
		linked, err := filepath.EvalSymlinks(target)
		if err != nil || !pathInside(root, filepath.Clean(linked)) {
			continue
		}
		st, err := os.Stat(linked)
		if err != nil {
			continue
		}
		itemPath := name
		if rel != "" {
			itemPath = rel + "/" + name
		}
		if st.IsDir() {
			entries = append(entries, LibraryEntry{Name: name, Path: itemPath, Directory: true})
			continue
		}
		if st.Mode().IsRegular() && isLibraryModel(name) {
			entries = append(entries, LibraryEntry{Name: name, Path: itemPath, Directory: false})
		}
	}
	if rel == "" && ValidOwner(owner) {
		entries = append(entries, LibraryEntry{Name: ownedFolder, Path: ownedFolder, Directory: true})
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

// folderRank puts the two model collections first when listing the models
// root. Nested folders keep directories ahead of files.
func folderRank(rel string, entry LibraryEntry) int {
	if rel != "" {
		if entry.Directory {
			return 0
		}
		return 1
	}
	switch entry.Name {
	case "library":
		if entry.Directory {
			return 0
		}
	case "gnl":
		if entry.Directory {
			return 1
		}
	case ownedFolder:
		if entry.Directory {
			return 2
		}
	}
	if entry.Directory {
		return 3
	}
	return 4
}

// listOwnedFolder lists this person's saved model files. Companions stay
// hidden. The folder is empty, and still available, when they have none.
func listOwnedFolder(owner string) (LibraryListing, error) {
	if !ValidOwner(owner) {
		return LibraryListing{}, fmt.Errorf("unknown model folder %q", ownedFolder)
	}
	st, err := currentStore()
	if err != nil {
		return LibraryListing{}, err
	}
	names, err := st.List(owner)
	if err != nil {
		return LibraryListing{}, err
	}
	var entries []LibraryEntry
	for _, name := range names {
		if !isLibraryModel(name) {
			continue
		}
		entries = append(entries, LibraryEntry{Name: name, Path: ownedFolder + "/" + name, Directory: false})
	}
	sort.Slice(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	parent := ""
	return LibraryListing{Path: ownedFolder, Parent: &parent, Entries: entries, Available: true}, nil
}

// modelDirectory is the folder of a path inside the models directory.
// The models root is an empty string. The path uses forward slashes.
func modelDirectory(modelPath string) string {
	slash := strings.Trim(strings.ReplaceAll(strings.TrimSpace(modelPath), "\\", "/"), "/")
	dir := path.Dir(slash)
	if dir == "." || dir == "/" {
		return ""
	}
	return dir
}

// imageTypes are the raster types Info images may use. SVG is omitted
// because a document served as SVG can run script when opened directly.
var imageTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".bmp":  "image/bmp",
}

// OpenModelImage opens one image under the models directory.
// rel is relative to that directory. Absolute paths, "..", and anything
// that is not a raster image are rejected. The caller closes the file.
func OpenModelImage(rel string) (*os.File, string, error) {
	rel = strings.TrimSpace(rel)
	rel = strings.Trim(strings.ReplaceAll(rel, "\\", "/"), "/")
	if err := rejectModelPath(rel); err != nil {
		return nil, "", err
	}
	ctype, ok := imageTypes[strings.ToLower(filepath.Ext(rel))]
	if !ok {
		return nil, "", fmt.Errorf("not an image")
	}
	root, err := ModelsDir()
	if err != nil {
		return nil, "", err
	}
	full := filepath.Join(root, filepath.FromSlash(rel))
	if !pathInside(root, full) {
		return nil, "", fmt.Errorf("model path escapes the models directory")
	}
	resolved, err := filepath.EvalSymlinks(full)
	if err != nil {
		return nil, "", fmt.Errorf("unknown image %q", rel)
	}
	resolved = filepath.Clean(resolved)
	if !pathInside(root, resolved) {
		return nil, "", fmt.Errorf("model path escapes the models directory")
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return nil, "", fmt.Errorf("unknown image %q", rel)
	}
	if !info.Mode().IsRegular() {
		return nil, "", fmt.Errorf("image path is not a file")
	}
	const maxImageBytes = 32 << 20
	if info.Size() > maxImageBytes {
		return nil, "", fmt.Errorf("image file is too large")
	}
	f, err := os.Open(resolved)
	if err != nil {
		return nil, "", fmt.Errorf("unknown image %q", rel)
	}
	return f, ctype, nil
}

func isLibraryModel(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".nlogo", ".nlogox", ".nlogo3d", ".nlogox3d":
		return true
	default:
		return false
	}
}

// readModelFile reads a .nlogo or .nlogox file from ModelsDir.
// path must be relative. Any ".." segment, an absolute path, or a symlink
// that resolves outside the directory is rejected before the file is used.
func readModelFile(path string) (string, string, error) {
	if err := rejectModelPath(path); err != nil {
		return "", "", err
	}
	root, err := ModelsDir()
	if err != nil {
		return "", "", err
	}
	rel := filepath.Clean(filepath.FromSlash(strings.ReplaceAll(strings.TrimSpace(path), "\\", "/")))
	if rel == "." || rel == "" {
		return "", "", fmt.Errorf("model path is empty")
	}
	full := filepath.Join(root, rel)
	if !pathInside(root, full) {
		return "", "", fmt.Errorf("model path escapes the models directory")
	}
	resolved, err := filepath.EvalSymlinks(full)
	if err != nil {
		return "", "", fmt.Errorf("unknown model %q", path)
	}
	resolved = filepath.Clean(resolved)
	if !pathInside(root, resolved) {
		return "", "", fmt.Errorf("model path escapes the models directory")
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", "", fmt.Errorf("unknown model %q", path)
	}
	if !info.Mode().IsRegular() {
		return "", "", fmt.Errorf("model path is not a file")
	}
	if !isLibraryModel(filepath.Base(resolved)) {
		return "", "", fmt.Errorf("model file must be .nlogo, .nlogox, .nlogo3d, or .nlogox3d")
	}
	if info.Size() > maxModelBytes {
		return "", "", fmt.Errorf("model file is too large")
	}
	b, err := os.ReadFile(resolved)
	if err != nil {
		return "", "", fmt.Errorf("unknown model %q", path)
	}
	if len(b) > maxModelBytes {
		return "", "", fmt.Errorf("model file is too large")
	}
	return filepath.Base(rel), string(b), nil
}

func rejectModelPath(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("model path is empty")
	}
	if strings.ContainsRune(path, 0) {
		return fmt.Errorf("model path is invalid")
	}
	slash := strings.ReplaceAll(path, "\\", "/")
	if isAbsModelPath(slash) {
		return fmt.Errorf("model path must stay inside the models directory")
	}
	for _, part := range strings.Split(slash, "/") {
		if part == ".." {
			return fmt.Errorf("model path escapes the models directory")
		}
	}
	return nil
}

func isAbsModelPath(slash string) bool {
	if strings.HasPrefix(slash, "/") {
		return true
	}
	if len(slash) >= 2 && slash[1] == ':' {
		c := slash[0]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			return true
		}
	}
	return false
}

func pathInside(root, full string) bool {
	rel, err := filepath.Rel(root, filepath.Clean(full))
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return !filepath.IsAbs(rel)
}

// modelDisplayName keeps the file's base name for the session label.
// Directory components are dropped so a client cannot smuggle a path.
func modelDisplayName(filename string) string {
	filename = strings.TrimSpace(filename)
	filename = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, filename)
	filename = strings.ReplaceAll(filename, "\\", "/")
	if i := strings.LastIndex(filename, "/"); i >= 0 {
		filename = filename[i+1:]
	}
	filename = strings.TrimSpace(filename)
	if filename == "" || filename == "." || filename == ".." {
		return "model.nlogo"
	}
	const maxName = 180
	if len(filename) > maxName {
		ext := filepath.Ext(filename)
		if len(ext) >= maxName {
			ext = ext[:maxName]
		}
		filename = filename[:maxName-len(ext)] + ext
	}
	return filename
}
