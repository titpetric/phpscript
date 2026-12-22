package bindings

import (
	"path/filepath"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("path/filepath"), func(rt *runner.Runtime) {
		gobind.For("path/filepath").
			// Runtime\Go\Path\Filepath\Abs returns an absolute path for $path.
			Bind("Abs", filepath.Abs).
			// Runtime\Go\Path\Filepath\Base returns the last element of $path.
			Bind("Base", filepath.Base).
			// Runtime\Go\Path\Filepath\Clean returns the shortest lexical path for $path.
			Bind("Clean", filepath.Clean).
			// Runtime\Go\Path\Filepath\Dir returns all but the last element of $path.
			Bind("Dir", filepath.Dir).
			// Runtime\Go\Path\Filepath\EvalSymlinks returns $path after resolving symlinks.
			Bind("EvalSymlinks", filepath.EvalSymlinks).
			// Runtime\Go\Path\Filepath\Ext returns the file extension of $path, with its dot.
			Bind("Ext", filepath.Ext).
			// Runtime\Go\Path\Filepath\FromSlash converts slash-separated $path to the native separator.
			Bind("FromSlash", filepath.FromSlash).
			// Runtime\Go\Path\Filepath\Glob returns the paths matching the shell $pattern.
			Bind("Glob", filepath.Glob).
			// Runtime\Go\Path\Filepath\HasPrefix reports whether $p begins with $prefix.
			Bind("HasPrefix", filepath.HasPrefix).
			// Runtime\Go\Path\Filepath\IsAbs reports whether $path is absolute.
			Bind("IsAbs", filepath.IsAbs).
			// Runtime\Go\Path\Filepath\IsLocal reports whether $path is local to its platform.
			Bind("IsLocal", filepath.IsLocal).
			// Runtime\Go\Path\Filepath\Join joins the elements into one cleaned path.
			Bind("Join", filepath.Join).
			// Runtime\Go\Path\Filepath\Localize returns $path in the platform's local form.
			Bind("Localize", filepath.Localize).
			// Runtime\Go\Path\Filepath\Match reports whether $name matches the shell $pattern.
			Bind("Match", filepath.Match).
			// Runtime\Go\Path\Filepath\Rel returns the relative path from $basePath to $targPath.
			Bind("Rel", filepath.Rel).
			// Runtime\Go\Path\Filepath\SplitList splits $path into its separator-list elements.
			Bind("SplitList", filepath.SplitList).
			// Runtime\Go\Path\Filepath\ToSlash converts $path to slash separators.
			Bind("ToSlash", filepath.ToSlash).
			// Runtime\Go\Path\Filepath\VolumeName returns the volume name of $path.
			Bind("VolumeName", filepath.VolumeName).
			// Runtime\Go\Path\Filepath\Separator is the native path separator.
			Bind("Separator", filepath.Separator).
			// Runtime\Go\Path\Filepath\ErrBadPattern reports a malformed shell pattern.
			Bind("ErrBadPattern", filepath.ErrBadPattern).
			// Runtime\Go\Path\Filepath\SkipAll tells WalkDir to stop walking.
			Bind("SkipAll", filepath.SkipAll).
			// Runtime\Go\Path\Filepath\SkipDir tells WalkDir to skip the directory.
			Bind("SkipDir", filepath.SkipDir).
			Register(rt)
	})
}
