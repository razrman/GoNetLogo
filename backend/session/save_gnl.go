package session

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// SaveResult is one model written into the signed-in person's My Models,
// or the anonymous browser's My Models when nobody is signed in.
type SaveResult struct {
	// Path is the Open path, mine/<file>.
	Path string
	// Name is the file name, including its extension.
	Name string
	// Copied are companion files placed next to the new model.
	Copied []string
	// Skipped are relative paths that were not copied. My Models is flat.
	Skipped []string
}

const ownedFolder = "mine"

// SaveOwned writes the loaded model into this person's saved models.
// A file opened from My Models is updated in place. A shipped gnl model,
// a library model, or an upload becomes Name (1), Name (2), and so on.
// The number is the next free one in that person's files, and it also
// skips any name that already exists in the shipped gnl folder.
// library/ and models/gnl are never written.
func (s *Session) SaveOwned(owner string) (SaveResult, error) {
	if !ValidOwner(owner) {
		return SaveResult{}, fmt.Errorf("saved model path is invalid")
	}
	s.mu.Lock()
	if s.model == nil || s.modelSource == "" {
		s.mu.Unlock()
		return SaveResult{}, fmt.Errorf("no model is loaded")
	}
	if err := s.rejectIfActiveLocked("save"); err != nil {
		s.mu.Unlock()
		return SaveResult{}, err
	}
	source := s.modelSource
	modelName := s.modelName
	dir := ""
	if s.modelDir != nil {
		dir = *s.modelDir
	}
	ownedFile := s.ownedFile
	ownedDir := s.ownedDir
	scratch := s.scratch
	s.mu.Unlock()

	st, err := currentStore()
	if err != nil {
		return SaveResult{}, err
	}
	stem, ext := splitModelName(modelDisplayName(modelName))
	if ext == "" {
		ext = ".nlogox"
	}
	taken, err := takenSaveNames(st, owner)
	if err != nil {
		return SaveResult{}, err
	}
	name := ""
	inPlace := false
	if ownedFile != "" && validBaseName(ownedFile) {
		has, hasErr := st.Has(owner, ownedFile)
		if hasErr != nil {
			return SaveResult{}, hasErr
		}
		if has {
			name = ownedFile
			inPlace = true
		}
	}
	if !inPlace {
		name, err = nextCopyName(stem, ext, taken)
		if err != nil {
			return SaveResult{}, err
		}
	}
	if err := st.Put(owner, name, []byte(source)); err != nil {
		return SaveResult{}, err
	}
	from := companionSourceDir(dir, ownedDir)
	copied, skipped := storeCompanions(st, owner, from, source)
	localDir := materializeOwned(scratch, name, source, st, owner, copied)

	s.mu.Lock()
	s.modelName = name
	s.modelDir = nil
	s.ownedFile = name
	if localDir != "" {
		s.ownedDir = localDir
	}
	if s.vm != nil {
		s.applyModelDirLocked(s.vm)
	}
	s.broadcastLocked()
	s.mu.Unlock()
	return SaveResult{Path: ownedFolder + "/" + name, Name: name, Copied: copied, Skipped: skipped}, nil
}

// LoadOwned opens one file from this person's My Models, including
// companion files named in the model, and points the session at that file.
func (s *Session) LoadOwned(owner, name string) error {
	if !ValidOwner(owner) || !validBaseName(name) || !isLibraryModel(name) {
		return fmt.Errorf("unknown saved model %q", name)
	}
	st, err := currentStore()
	if err != nil {
		return err
	}
	body, err := st.Read(owner, name)
	if err != nil {
		return err
	}
	s.mu.Lock()
	scratch := s.scratch
	s.mu.Unlock()
	local := materializeOwned(scratch, name, string(body), st, owner, nil)
	if err := s.useModelFrom(name, string(body), nil); err != nil {
		return err
	}
	s.mu.Lock()
	s.ownedFile = name
	if local != "" {
		s.ownedDir = local
	}
	if s.vm != nil {
		s.applyModelDirLocked(s.vm)
	}
	s.broadcastLocked()
	s.mu.Unlock()
	return nil
}

// OwnedModelName reports the file name of a My Models path.
func OwnedModelName(path string) (string, bool) {
	slash := strings.Trim(strings.ReplaceAll(strings.TrimSpace(path), "\\", "/"), "/")
	if !strings.HasPrefix(slash, ownedFolder+"/") {
		return "", false
	}
	name := strings.TrimPrefix(slash, ownedFolder+"/")
	if strings.Contains(name, "/") || !validBaseName(name) {
		return "", false
	}
	return name, true
}

func takenSaveNames(st SaveStore, owner string) (map[string]struct{}, error) {
	taken := map[string]struct{}{}
	names, err := st.List(owner)
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		taken[name] = struct{}{}
	}
	for name := range shippedGNLNames() {
		taken[name] = struct{}{}
	}
	return taken, nil
}

func shippedGNLNames() map[string]struct{} {
	names := map[string]struct{}{}
	root, err := ModelsDir()
	if err != nil {
		return names
	}
	entries, err := os.ReadDir(filepath.Join(root, "gnl"))
	if err != nil {
		return names
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == "" || strings.HasPrefix(name, ".") || !entry.Type().IsRegular() {
			continue
		}
		if validBaseName(name) {
			names[name] = struct{}{}
		}
	}
	return names
}

// nextCopyName is the next Windows-style copy that is not already taken.
// "Fire" becomes "Fire (1)", then "Fire (2)". "Foo (2)" becomes "Foo (3)",
// never "Foo (2) (1)". taken includes this person's files and the shipped
// gnl names.
func nextCopyName(stem, ext string, taken map[string]struct{}) (string, error) {
	base, number := copyBase(stem)
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == ".." || strings.ContainsAny(base, `/\`) || !validBaseName(base+ext) {
		return "", fmt.Errorf("model name cannot be saved")
	}
	start := 1
	if number > 0 {
		start = number + 1
	}
	for n := start; n < 10000; n++ {
		name := fmt.Sprintf("%s (%d)%s", base, n, ext)
		if !validBaseName(name) {
			return "", fmt.Errorf("model name cannot be saved")
		}
		if _, ok := taken[name]; !ok {
			return name, nil
		}
	}
	return "", fmt.Errorf("no free name for %s", base)
}

var copySuffix = regexp.MustCompile(`^(.*) \(([1-9][0-9]*)\)$`)

// copyBase strips one trailing " (N)" and returns that N. A name with no
// suffix has number 0.
func copyBase(stem string) (string, int) {
	m := copySuffix.FindStringSubmatch(strings.TrimSpace(stem))
	if m == nil {
		return strings.TrimSpace(stem), 0
	}
	n, err := strconv.Atoi(m[2])
	if err != nil {
		return strings.TrimSpace(stem), 0
	}
	base := strings.TrimSpace(m[1])
	if base == "" {
		return strings.TrimSpace(stem), 0
	}
	return base, n
}

var quotedFile = regexp.MustCompile(`"([^"\\\r\n]+)"`)

// companionSourceDir is the folder the loaded model was read from.
// An owned save uses its scratch copy. A library or shipped model uses
// that folder under the models directory.
func companionSourceDir(modelDir, ownedDir string) string {
	if ownedDir != "" {
		return ownedDir
	}
	modelDir = strings.Trim(filepath.ToSlash(modelDir), "/")
	if modelDir == "" || modelDir == ownedFolder {
		return ""
	}
	root, err := ModelsDir()
	if err != nil {
		return ""
	}
	full := filepath.Join(root, filepath.FromSlash(modelDir))
	if !pathInside(root, full) {
		return ""
	}
	return full
}

// storeCompanions copies files named in source that sit beside the model.
// A path with a folder is skipped: My Models has no subfolders. A file
// that is already in this person's saves is left as it is.
func storeCompanions(st SaveStore, owner, from, source string) (copied, skipped []string) {
	copied = []string{}
	skipped = []string{}
	if from == "" {
		return copied, skipped
	}
	seen := map[string]bool{}
	for _, m := range quotedFile.FindAllStringSubmatch(source, -1) {
		raw := strings.TrimSpace(m[1])
		if raw == "" || seen[raw] {
			continue
		}
		seen[raw] = true
		slash := strings.ReplaceAll(raw, "\\", "/")
		if strings.Contains(slash, "..") || strings.Contains(slash, ":") || strings.HasPrefix(slash, "/") {
			continue
		}
		if strings.Contains(slash, "/") {
			if looksLikeFile(slash) {
				skipped = append(skipped, slash)
			}
			continue
		}
		if !looksLikeFile(slash) || isLibraryModel(slash) || !validBaseName(slash) {
			continue
		}
		src := filepath.Join(from, slash)
		info, err := os.Stat(src)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		has, err := st.Has(owner, slash)
		if err != nil || has {
			if has {
				skipped = append(skipped, slash+" (already in My Models)")
			}
			continue
		}
		body, err := os.ReadFile(src)
		if err != nil {
			skipped = append(skipped, slash)
			continue
		}
		if err := st.Put(owner, slash, body); err != nil {
			skipped = append(skipped, slash)
			continue
		}
		copied = append(copied, slash)
	}
	return copied, skipped
}

// materializeOwned writes the model and the named companions into the
// session scratch directory so file primitives can open them.
// copied lists companions just stored; a nil list means every quoted
// companion already in the store, which is the open path.
func materializeOwned(scratch, name, source string, st SaveStore, owner string, copied []string) string {
	if scratch == "" || !validBaseName(name) {
		return ""
	}
	dir := filepath.Join(scratch, "owned")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return ""
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o600); err != nil {
		return ""
	}
	want := map[string]bool{}
	if copied != nil {
		for _, name := range copied {
			want[name] = true
		}
	} else {
		for _, m := range quotedFile.FindAllStringSubmatch(source, -1) {
			raw := strings.TrimSpace(strings.ReplaceAll(m[1], "\\", "/"))
			if validBaseName(raw) && !strings.Contains(raw, "/") && looksLikeFile(raw) && !isLibraryModel(raw) {
				want[raw] = true
			}
		}
	}
	for file := range want {
		body, err := st.Read(owner, file)
		if err != nil {
			continue
		}
		_ = os.WriteFile(filepath.Join(dir, file), body, 0o600)
	}
	return dir
}

func looksLikeFile(name string) bool {
	base := pathBase(name)
	return strings.Contains(base, ".") && base != "." && base != ".."
}

func pathBase(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		return name[i+1:]
	}
	return name
}
