package session

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// SaveStore is one person's saved models. Keys are a single file name.
// The owner id is checked before it is used as a path or an object prefix.
type SaveStore interface {
	List(owner string) ([]string, error)
	Read(owner, name string) ([]byte, error)
	Put(owner, name string, body []byte) error
	Has(owner, name string) (bool, error)
}

var (
	saveStoreMu sync.Mutex
	saveStoreOv SaveStore
)

// SetSaveStore replaces the process store. Tests use it for a fake.
// A nil value returns the process to the environment store.
func SetSaveStore(st SaveStore) {
	saveStoreMu.Lock()
	saveStoreOv = st
	saveStoreMu.Unlock()
}

// SaveStoreDescription is the store the process will use, for the startup log.
func SaveStoreDescription() string {
	if b := strings.TrimSpace(os.Getenv(envSavesBucket)); b != "" {
		return "s3://" + b + "/users/"
	}
	dir := strings.TrimSpace(os.Getenv(envSavesDir))
	if dir == "" {
		dir = defaultSavesDir
	}
	return "dir:" + dir
}

func currentStore() (SaveStore, error) {
	saveStoreMu.Lock()
	ov := saveStoreOv
	saveStoreMu.Unlock()
	if ov != nil {
		return ov, nil
	}
	if b := strings.TrimSpace(os.Getenv(envSavesBucket)); b != "" {
		return openS3Store(b)
	}
	dir := strings.TrimSpace(os.Getenv(envSavesDir))
	if dir == "" {
		dir = defaultSavesDir
	}
	return OpenDirStore(dir)
}

const (
	envSavesBucket  = "GONETLOGO_SAVES_BUCKET"
	envSavesDir     = "GONETLOGO_SAVES_DIR"
	defaultSavesDir = "data/saves"
)

// ValidOwner is an account id or an anonymous browser id.
// It is a single path segment: lowercase letters, digits, hyphen, underscore.
func ValidOwner(id string) bool {
	if len(id) < 16 || len(id) > 128 {
		return false
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

func validBaseName(name string) bool {
	if name == "" || len(name) > 180 || name == "." || name == ".." || strings.HasPrefix(name, ".") {
		return false
	}
	if strings.ContainsAny(name, `/\`) || strings.ContainsRune(name, 0) {
		return false
	}
	for _, r := range name {
		if r < 32 || r == 127 {
			return false
		}
	}
	return true
}

// DirStore keeps one directory per owner under root/users/<owner>/.
type DirStore struct {
	root string
}

// OpenDirStore creates the root if it is missing.
func OpenDirStore(root string) (*DirStore, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return nil, fmt.Errorf("saves directory is empty")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o700); err != nil {
		return nil, err
	}
	return &DirStore{root: abs}, nil
}

func (d *DirStore) file(owner, name string) (string, error) {
	if !ValidOwner(owner) || !validBaseName(name) {
		return "", fmt.Errorf("saved model path is invalid")
	}
	full := filepath.Join(d.root, "users", owner, name)
	if !pathInside(d.root, full) {
		return "", fmt.Errorf("saved model path is invalid")
	}
	parent := filepath.Join(d.root, "users", owner)
	rel, err := filepath.Rel(parent, full)
	if err != nil || rel != name {
		return "", fmt.Errorf("saved model path is invalid")
	}
	return full, nil
}

func (d *DirStore) List(owner string) ([]string, error) {
	if !ValidOwner(owner) {
		return nil, fmt.Errorf("saved model path is invalid")
	}
	dir := filepath.Join(d.root, "users", owner)
	if !pathInside(d.root, dir) {
		return nil, fmt.Errorf("saved model path is invalid")
	}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if !validBaseName(name) || !entry.Type().IsRegular() {
			continue
		}
		names = append(names, name)
	}
	return names, nil
}

func (d *DirStore) Read(owner, name string) ([]byte, error) {
	full, err := d.file(owner, name)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(full)
	if err != nil || !st.Mode().IsRegular() {
		return nil, fmt.Errorf("unknown saved model %q", name)
	}
	if st.Size() > maxModelBytes {
		return nil, fmt.Errorf("saved model is too large")
	}
	b, err := os.ReadFile(full)
	if err != nil {
		return nil, fmt.Errorf("unknown saved model %q", name)
	}
	if len(b) > maxModelBytes {
		return nil, fmt.Errorf("saved model is too large")
	}
	return b, nil
}

func (d *DirStore) Put(owner, name string, body []byte) error {
	if len(body) > maxModelBytes {
		return fmt.Errorf("saved model is too large")
	}
	full, err := d.file(owner, name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
		return err
	}
	return os.WriteFile(full, body, 0o600)
}

func (d *DirStore) Has(owner, name string) (bool, error) {
	full, err := d.file(owner, name)
	if err != nil {
		return false, err
	}
	st, err := os.Stat(full)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return st.Mode().IsRegular(), nil
}
