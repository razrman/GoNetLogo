package session

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// SaveResult is one model written into models/gnl.
type SaveResult struct {
	// Path is relative to the models directory.
	Path string
	// Name is the file name, including its extension.
	Name string
	// Copied are companion files placed next to the new model.
	Copied []string
	// Skipped are relative paths that were not copied. gnl has no subfolders.
	Skipped []string
}

// SaveGNL writes the loaded model into models/gnl. A model opened from
// gnl is overwritten in place. Anything else becomes Name (1), Name (2),
// and so on: the lowest free number, or the next number when the name
// already ends in (N). library/ is never written.
func (s *Session) SaveGNL() (SaveResult, error) {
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
	s.mu.Unlock()

	root, err := ModelsDir()
	if err != nil {
		return SaveResult{}, err
	}
	gnl := filepath.Join(root, "gnl")
	if err := os.MkdirAll(gnl, 0o755); err != nil {
		return SaveResult{}, fmt.Errorf("could not create gnl: %w", err)
	}
	stem, ext := splitModelName(modelDisplayName(modelName))
	if ext == "" {
		ext = ".nlogox"
	}
	name := ""
	inPlace := false
	if filepath.ToSlash(strings.Trim(dir, "/")) == "gnl" {
		candidate := filepath.Base(stem + ext)
		full := filepath.Join(gnl, candidate)
		if st, statErr := os.Stat(full); statErr == nil && st.Mode().IsRegular() && pathInside(gnl, full) {
			name = candidate
			inPlace = true
		}
	}
	if !inPlace {
		name, err = nextGNLName(gnl, stem, ext)
		if err != nil {
			return SaveResult{}, err
		}
	}
	full := filepath.Join(gnl, name)
	if !pathInside(gnl, full) || filepath.Base(full) != name {
		return SaveResult{}, fmt.Errorf("save path is not in gnl")
	}
	if err := writeModelFile(full, source, inPlace); err != nil {
		return SaveResult{}, err
	}
	var copied, skipped []string
	if !inPlace && dir != "" && filepath.ToSlash(strings.Trim(dir, "/")) != "gnl" {
		copied, skipped = copyFlatResources(root, dir, gnl, source)
	}
	if copied == nil {
		copied = []string{}
	}
	if skipped == nil {
		skipped = []string{}
	}

	s.mu.Lock()
	s.modelName = name
	gnlDir := "gnl"
	s.modelDir = &gnlDir
	if s.vm != nil {
		s.applyModelDirLocked(s.vm)
	}
	s.broadcastLocked()
	s.mu.Unlock()
	return SaveResult{Path: "gnl/" + name, Name: name, Copied: copied, Skipped: skipped}, nil
}

// nextGNLName is the next Windows-style copy in dir.
// "Fire" becomes "Fire (1)", then "Fire (2)". "Foo (2)" becomes "Foo (3)",
// never "Foo (2) (1)".
func nextGNLName(dir, stem, ext string) (string, error) {
	base, number := copyBase(stem)
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == ".." || strings.ContainsAny(base, `/\`) {
		return "", fmt.Errorf("model name cannot be saved")
	}
	start := 1
	if number > 0 {
		start = number + 1
	}
	for n := start; n < 10000; n++ {
		name := fmt.Sprintf("%s (%d)%s", base, n, ext)
		full := filepath.Join(dir, name)
		if !pathInside(dir, full) {
			return "", fmt.Errorf("model name cannot be saved")
		}
		if _, err := os.Stat(full); os.IsNotExist(err) {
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

func writeModelFile(path, source string, inPlace bool) error {
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if !inPlace {
		flags = os.O_WRONLY | os.O_CREATE | os.O_EXCL
	}
	f, err := os.OpenFile(path, flags, 0o644)
	if err != nil {
		return fmt.Errorf("could not write %s: %w", filepath.Base(path), err)
	}
	_, werr := io.WriteString(f, source)
	cerr := f.Close()
	if werr != nil {
		return werr
	}
	return cerr
}

var quotedFile = regexp.MustCompile(`"([^"\\\r\n]+)"`)

// copyFlatResources copies files named in source that sit beside the
// original model. A path with a folder is skipped: gnl has no subfolders.
// An existing gnl file is left as it is.
func copyFlatResources(root, modelDir, gnl, source string) (copied, skipped []string) {
	copied = []string{}
	skipped = []string{}
	seen := map[string]bool{}
	from := filepath.Join(root, filepath.FromSlash(modelDir))
	if !pathInside(root, from) {
		return copied, skipped
	}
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
		if !looksLikeFile(slash) || isLibraryModel(slash) {
			continue
		}
		src := filepath.Join(from, slash)
		if !pathInside(from, src) {
			continue
		}
		st, err := os.Stat(src)
		if err != nil || !st.Mode().IsRegular() {
			continue
		}
		dest := filepath.Join(gnl, slash)
		if !pathInside(gnl, dest) {
			continue
		}
		if _, err := os.Stat(dest); err == nil {
			skipped = append(skipped, slash+" (already in gnl)")
			continue
		}
		if err := copyFile(src, dest); err != nil {
			skipped = append(skipped, slash)
			continue
		}
		copied = append(copied, slash)
	}
	return copied, skipped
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

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, cerr := io.Copy(out, in)
	werr := out.Close()
	if cerr != nil {
		return cerr
	}
	return werr
}
