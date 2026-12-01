package archive

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Extract unpacks a gzip or plain tar archive into dst, stripping one top directory.
func Extract(body []byte, dst string) error {
	return unpack(body, dst, true)
}

// ExtractFlat unpacks an archive into dst with every path unchanged.
func ExtractFlat(body []byte, dst string) error {
	return unpack(body, dst, false)
}

func unpack(body []byte, dst string, stripTop bool) error {
	reader := bytes.NewReader(body)
	var src io.Reader = reader
	if len(body) > 2 && body[0] == 0x1f && body[1] == 0x8b {
		gz, err := gzip.NewReader(reader)
		if err != nil {
			return err
		}
		defer gz.Close()
		src = gz
	}
	entries, err := readTar(src)
	if err != nil {
		return err
	}
	prefix := ""
	if stripTop {
		prefix = commonPrefix(entries)
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, entry := range entries {
		name := strings.TrimPrefix(entry.Name, prefix)
		if name == "" {
			continue
		}
		if err := writeEntry(dst, name, entry); err != nil {
			return err
		}
	}
	return nil
}

type tarEntry struct {
	Name string
	Link string
	Mode os.FileMode
	Data []byte
	Dir  bool
}

func readTar(src io.Reader) ([]tarEntry, error) {
	var entries []tarEntry
	tr := tar.NewReader(src)
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return entries, nil
		}
		if err != nil {
			return nil, err
		}
		if header.Typeflag != tar.TypeReg && header.Typeflag != tar.TypeDir && header.Typeflag != tar.TypeSymlink {
			continue
		}
		name, err := safeName(header.Name)
		if err != nil {
			return nil, err
		}
		entry := tarEntry{Name: name, Mode: os.FileMode(header.Mode).Perm(), Dir: header.Typeflag == tar.TypeDir}
		if header.Typeflag == tar.TypeSymlink {
			entry.Link = header.Linkname
		}
		if !entry.Dir && entry.Link == "" {
			data, err := io.ReadAll(tr)
			if err != nil {
				return nil, err
			}
			entry.Data = data
		}
		entries = append(entries, entry)
	}
}

func safeName(name string) (string, error) {
	clean := filepath.ToSlash(filepath.Clean(name))
	if strings.HasPrefix(clean, "/") || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", errors.New("archive entry escapes the destination: " + name)
	}
	return strings.TrimPrefix(clean, "./"), nil
}

// commonPrefix returns the single top directory every entry shares.
func commonPrefix(entries []tarEntry) string {
	prefix := ""
	for _, entry := range entries {
		name := entry.Name
		if entry.Dir {
			name += "/"
		}
		first, _, found := strings.Cut(name, "/")
		if !found {
			return ""
		}
		if prefix == "" {
			prefix = first + "/"
			continue
		}
		if first+"/" != prefix {
			return ""
		}
	}
	return prefix
}

func writeEntry(dst, name string, entry tarEntry) error {
	target := filepath.Join(dst, filepath.FromSlash(name))
	if entry.Dir {
		return os.MkdirAll(target, entry.Mode|0o700)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	if entry.Link != "" {
		if err := safeLink(entry.Link); err != nil {
			return err
		}
		_ = os.Remove(target)
		return os.Symlink(entry.Link, target)
	}
	return os.WriteFile(target, entry.Data, entry.Mode|0o600)
}

func safeLink(link string) error {
	slashed := filepath.ToSlash(link)
	if strings.HasPrefix(slashed, "/") {
		return errors.New("archive symlink escapes the destination: " + link)
	}
	for _, part := range strings.Split(slashed, "/") {
		if part == ".." {
			return errors.New("archive symlink escapes the destination: " + link)
		}
	}
	return nil
}
