package sumfile

import (
	"errors"
	"io/fs"
	"os"

	"github.com/goccy/go-yaml"
)

// File is the phpscript.sum document.
type File struct {
	Packages []Package `yaml:"packages"`
}

// Load reads path, answering an empty document when the file is absent.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &File{}, nil
	}
	if err != nil {
		return nil, err
	}
	var file File
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	return &file, nil
}

// Save writes the document to path.
func (f *File) Save(path string) error {
	data, err := yaml.Marshal(f)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Add replaces the entry with the same reference and path, or appends it.
func (f *File) Add(pkg Package) {
	for i := range f.Packages {
		if f.Packages[i].Key() == pkg.Key() {
			f.Packages[i] = pkg
			return
		}
	}
	f.Packages = append(f.Packages, pkg)
}

// Get returns the entry with the same reference and path.
func (f *File) Get(pkg Package) (Package, bool) {
	for _, entry := range f.Packages {
		if entry.Key() == pkg.Key() {
			return entry, true
		}
	}
	return Package{}, false
}
