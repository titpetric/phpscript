// Package files holds the filesystem shims phpscript exposes to PHP: path
// helpers, reads, writes, streams, and the uploaded-file functions that go with
// $_FILES. They sit here, not in stdlib, because they are the only
// standard-library part bound to a host directory. A host that runs untrusted
// scripts may leave them out.
//
// Go's fs.FS only reads and writes (fopen/fwrite/mkdir) use the os package
// against the same root; the runner's include resolution still uses the fs.FS
// abstraction passed to runner.New.
package ps

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/titpetric/phpscript/runner"
)

// init contributes the filesystem bindings rooted at the process working directory.

// RegisterFiles installs the filesystem shims rooted at the working directory.
func RegisterFiles(rt *runner.Runtime) {
	RegisterFilesRoot(rt, ".")
}

// RegisterFilesRoot installs the filesystem shims rooted at dir, replacing whatever root stands before it.
func RegisterFilesRoot(rt *runner.Runtime, dir string) {
	r := filesRoot{rt: rt, dir: dir}
	r.writable = WritableRoots(dir, rt.WritablePaths())

	registerPaths(rt)
	registerWorkDir(rt)
	registerReads(rt, r)
	registerStat(rt, r)
	registerDirs(rt, r)
	registerStreamReads(rt)
	registerWrites(rt, r)
	registerStreams(rt, r)
	registerCSV(rt)
	registerUploads(rt, r)
}

// root is the bound directory and the runtime the shims read through.
type filesRoot struct {
	rt  *runner.Runtime
	dir string

	// writable is the resolved writable_paths allowlist. An empty list means
	// no restriction. A configuration that names none gets that.
	writable []string
}

func (r filesRoot) resolve(p string) string {
	rel, _ := r.fsPath(p)
	return filepath.Join(r.dir, filepath.FromSlash(rel))
}

func (r filesRoot) fsPath(p string) (string, bool) {
	if p == "" {
		return "", false
	}
	return r.rt.ResolvePath(p), true
}

func (r filesRoot) uploadPath(p string) (string, bool) {
	if !filepath.IsAbs(p) {
		return "", false
	}
	request, ok := runner.RequestContext(r.rt.Context())
	if !ok || !request.IsUpload(p) {
		return "", false
	}
	return path.Clean(filepath.ToSlash(p)), true
}

func (r filesRoot) unresolve(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	prefix := filepath.Clean(r.dir) + string(filepath.Separator)
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, filepath.ToSlash(strings.TrimPrefix(name, prefix)))
	}
	return out
}

func (r filesRoot) globSpelling(pattern string, matches []string) []string {
	if len(matches) == 0 {
		return nil
	}
	out := make([]string, 0, len(matches))
	if strings.HasPrefix(filepath.ToSlash(pattern), "/") {
		for _, match := range matches {
			out = append(out, "/"+match)
		}
		return out
	}
	prefix := r.rt.WorkDir()
	if prefix == "" || prefix == "." {
		return matches
	}
	for _, match := range matches {
		out = append(out, strings.TrimPrefix(match, prefix+"/"))
	}
	return out
}

func (r filesRoot) resolveWrite(fn, p string) (string, error) {
	name := r.resolve(p)
	if r.writableAllows(name) {
		return name, nil
	}
	return name, fmt.Errorf("%s(%s): writable_paths allows %s", fn, p, strings.Join(r.writable, ", "))
}

func (r filesRoot) writableAllows(name string) bool {
	if len(r.writable) == 0 {
		return true
	}
	for _, allowed := range r.writable {
		if Within(name, allowed) {
			return true
		}
	}
	return false
}

// Within reports whether name is dir or something beneath.
func Within(name, dir string) bool {
	if name == dir {
		return true
	}
	return strings.HasPrefix(name, strings.TrimSuffix(dir, string(filepath.Separator))+string(filepath.Separator))
}

// HostPath maps a path a script supplied onto the host filesystem beneath dir.
func HostPath(rt *runner.Runtime, dir, p string) string {
	if p == "" {
		return ""
	}
	return filepath.Join(dir, filepath.FromSlash(rt.ResolvePath(p)))
}

// WritableRoots resolves the configured writable_paths against the shims' root.
func WritableRoots(dir string, paths []string) []string {
	if len(paths) == 0 {
		return nil
	}
	roots := make([]string, 0, len(paths))
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if filepath.IsAbs(p) {
			roots = append(roots, filepath.Clean(p))
			continue
		}
		clean := path.Clean("/" + filepath.ToSlash(p))
		roots = append(roots, filepath.Join(dir, filepath.FromSlash(clean)))
	}
	return roots
}
