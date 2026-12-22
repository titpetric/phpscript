package ps

import (
	iofs "io/fs"
	"os"
	stdpath "path"
	"reflect"
	"sort"
	"strings"

	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/runner"
)

func registerStat(rt *runner.Runtime, r filesRoot) {
	// is_file reports whether $filename names an ordinary file, in the source
	// filesystem or on the host. A directory does not qualify. Nor does a
	// missing path.
	rt.RegisterFunc("is_file", func(filename string) bool {
		info, ok := r.stat(filename)
		return ok && info.Mode().IsRegular()
	})

	// is_dir reports whether $filename names a directory.
	rt.RegisterFunc("is_dir", func(filename string) bool {
		info, ok := r.stat(filename)
		return ok && info.IsDir()
	})

	// is_readable reports whether a script can open $filename for reading,
	// which here is whether it exists: a path inside the root is readable by
	// the process that is asking, and the source filesystem holds no
	// permission bits.
	rt.RegisterFunc("is_readable", func(filename string) bool {
		_, ok := r.stat(filename)
		return ok
	})

	// is_writable reports whether a script could write $filename, which reads
	// writable_paths and not the file mode; a path the allowlist refuses is
	// not writable whatever the host's permissions say. A path it allows is
	// writable even when the file does not exist yet.
	rt.RegisterFunc("is_writable", func(filename string) bool {
		_, err := r.resolveWrite("is_writable", filename)
		return err == nil
	})

	// is_executable reports whether $filename has an execute bit set on the
	// host; a file that exists only in the source filesystem is not
	// executable, because there is no file there to run.
	rt.RegisterFunc("is_executable", func(filename string) bool {
		info, err := os.Stat(r.resolve(filename))
		return err == nil && info.Mode().Perm()&0o111 != 0
	})

	// filesize returns the size of $filename in bytes, or false when nothing
	// is there.
	rt.RegisterFunc("filesize", func(filename string) any {
		info, ok := r.stat(filename)
		if !ok {
			return false
		}
		return info.Size()
	})

	// filetype returns "file", "dir" or "link" for the type $filename names,
	// or false when nothing is there; it answers "file" for the exotic types
	// php can name - fifo, block, char, socket - because nothing inside a
	// source filesystem can have that type.
	rt.RegisterFunc("filetype", func(filename string) any {
		info, ok := r.stat(filename)
		if !ok {
			return false
		}
		switch {
		case info.IsDir():
			return "dir"
		case info.Mode()&iofs.ModeSymlink != 0:
			return "link"
		}
		return "file"
	})

	// stat returns the Unix stat fields of $filename under numeric and string keys, or false when nothing is there.
	rt.RegisterFunc("stat", func(filename string) any {
		info, ok := r.stat(filename)
		if !ok {
			return false
		}
		return statArray(info)
	})

	// lstat returns the Unix stat fields of $filename without following a symlink, or false when nothing is there.
	rt.RegisterFunc("lstat", func(filename string) any {
		info, ok := r.lstat(filename)
		if !ok {
			return false
		}
		return statArray(info)
	})

	// realpath returns $path written from the root, after resolving . and ..,
	// or false when nothing is there. php answers a host path. A runtime that
	// may serve its scripts out of an embedded tree has no host path to answer
	// with. This answers the spelling getcwd() and __DIR__ use.
	rt.RegisterFunc("realpath", func(path string) any {
		if _, ok := r.stat(path); !ok {
			return false
		}
		name, ok := r.fsPath(path)
		if !ok {
			return false
		}
		return "/" + strings.TrimPrefix(name, "/")
	})

	// scandir returns the names in the directory $directory, sorted, listing
	// "." and ".." first as php does; false when $directory is not a directory.
	rt.RegisterFunc("scandir", func(directory string) any {
		names, ok := r.readDir(directory)
		if !ok {
			return false
		}
		sort.Strings(names)

		out := make([]any, 0, len(names)+2)
		out = append(out, ".", "..")
		for _, name := range names {
			out = append(out, name)
		}
		return out
	})

	// pathinfo returns the parts of $path as an array of dirname, basename,
	// extension and filename; a path that has no extension dot returns no
	// extension key, which php omits. The call touches no filesystem and answers about a path
	// that does not exist.
	rt.RegisterFunc("pathinfo", func(path string) *model.Array {
		out := model.NewArraySize(4)
		out.Set("dirname", stdpath.Dir(strings.TrimRight(path, "/")))

		base := stdpath.Base(strings.TrimRight(path, "/"))
		out.Set("basename", base)

		if dot := strings.LastIndex(base, "."); dot > 0 {
			out.Set("extension", base[dot+1:])
			out.Set("filename", base[:dot])
			return out
		}
		out.Set("filename", base)
		return out
	})
}

func statArray(info iofs.FileInfo) *model.Array {
	values := statValues(info)
	names := []string{
		"dev", "ino", "mode", "nlink", "uid", "gid", "rdev",
		"size", "atime", "mtime", "ctime", "blksize", "blocks",
	}
	out := model.NewArraySize(len(names) * 2)
	for i, value := range values {
		out.Set(int64(i), value)
	}
	for i, name := range names {
		out.Set(name, values[i])
	}
	return out
}

func statValues(info iofs.FileInfo) []int64 {
	mtime := info.ModTime().Unix()
	values := []int64{
		0, 0, unixMode(info.Mode()), 1, 0, 0, 0,
		info.Size(), mtime, mtime, mtime, 0, 0,
	}
	sys := reflect.ValueOf(info.Sys())
	if sys.Kind() == reflect.Pointer {
		if sys.IsNil() {
			return values
		}
		sys = sys.Elem()
	}
	if sys.Kind() != reflect.Struct {
		return values
	}
	set := func(index int, fn func() (int64, bool)) {
		if value, ok := fn(); ok {
			values[index] = value
		}
	}
	set(0, func() (int64, bool) { return statInt(sys, "Dev") })
	set(1, func() (int64, bool) { return statInt(sys, "Ino") })
	set(2, func() (int64, bool) { return statInt(sys, "Mode") })
	set(3, func() (int64, bool) { return statInt(sys, "Nlink") })
	set(4, func() (int64, bool) { return statInt(sys, "Uid") })
	set(5, func() (int64, bool) { return statInt(sys, "Gid") })
	set(6, func() (int64, bool) { return statInt(sys, "Rdev") })
	set(8, func() (int64, bool) { return statTime(sys, "Atim", "Atimespec", "Atime") })
	set(9, func() (int64, bool) { return statTime(sys, "Mtim", "Mtimespec", "Mtime") })
	set(10, func() (int64, bool) { return statTime(sys, "Ctim", "Ctimespec", "Ctime") })
	set(11, func() (int64, bool) { return statInt(sys, "Blksize") })
	set(12, func() (int64, bool) { return statInt(sys, "Blocks") })
	return values
}

func statInt(value reflect.Value, names ...string) (int64, bool) {
	for _, name := range names {
		field := value.FieldByName(name)
		if !field.IsValid() {
			continue
		}
		switch field.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return field.Int(), true
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return int64(field.Uint()), true
		}
	}
	return 0, false
}

func statTime(value reflect.Value, names ...string) (int64, bool) {
	for _, name := range names {
		field := value.FieldByName(name)
		if !field.IsValid() || field.Kind() != reflect.Struct {
			continue
		}
		if sec, ok := statInt(field, "Sec"); ok {
			return sec, true
		}
	}
	return 0, false
}

func unixMode(mode iofs.FileMode) int64 {
	out := int64(mode.Perm())
	switch {
	case mode.IsDir():
		out |= 0o040000
	case mode&iofs.ModeSymlink != 0:
		out |= 0o120000
	case mode&iofs.ModeNamedPipe != 0:
		out |= 0o010000
	case mode&iofs.ModeSocket != 0:
		out |= 0o140000
	case mode&iofs.ModeDevice != 0 && mode&iofs.ModeCharDevice != 0:
		out |= 0o020000
	case mode&iofs.ModeDevice != 0:
		out |= 0o060000
	default:
		out |= 0o100000
	}
	if mode&iofs.ModeSetuid != 0 {
		out |= 0o004000
	}
	if mode&iofs.ModeSetgid != 0 {
		out |= 0o002000
	}
	if mode&iofs.ModeSticky != 0 {
		out |= 0o001000
	}
	return out
}

func (r filesRoot) stat(p string) (iofs.FileInfo, bool) {
	if name, ok := r.uploadPath(p); ok {
		info, err := os.Stat(name)
		return info, err == nil
	}
	if info, err := r.statSource(p); err == nil {
		return info, true
	}
	info, err := os.Stat(r.resolve(p))
	return info, err == nil
}

func (r filesRoot) lstat(p string) (iofs.FileInfo, bool) {
	if name, ok := r.uploadPath(p); ok {
		info, err := os.Lstat(name)
		return info, err == nil
	}
	if source := r.sourceFS(); source != nil {
		if name, ok := r.fsPath(p); ok {
			if info, err := iofs.Lstat(source, strings.TrimPrefix(name, "/")); err == nil {
				return info, true
			}
		}
	}
	info, err := os.Lstat(r.resolve(p))
	return info, err == nil
}

func (r filesRoot) readDir(p string) ([]string, bool) {
	if source := r.sourceFS(); source != nil {
		if name, ok := r.fsPath(p); ok {
			if entries, err := iofs.ReadDir(source, strings.TrimPrefix(name, "/")); err == nil {
				return entryNames(entries), true
			}
		}
	}

	entries, err := os.ReadDir(r.resolve(p))
	if err != nil {
		return nil, false
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, true
}

func entryNames(entries []iofs.DirEntry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}
