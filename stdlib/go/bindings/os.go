package bindings

import (
	"os"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("os"), func(rt *runner.Runtime) {
		gobind.For("os").
			// Runtime\Go\Os\Getenv returns the value of environment variable $key, or "" for a name the process does not hold.
			Bind("Getenv", os.Getenv).
			// Runtime\Go\Os\Stat returns a FileInfo describing $name, following a symlink, or an error when nothing is there.
			Bind("Stat", os.Stat).
			// Runtime\Go\Os\Lstat returns a FileInfo describing $name itself, without following a symlink.
			Bind("Lstat", os.Lstat).
			// Runtime\Go\Os\SameFile reports whether $file1 and $file2 describe the same file.
			Bind("SameFile", os.SameFile).
			// Runtime\Go\Os\IsNotExist reports whether $err says $name does not exist.
			Bind("IsNotExist", os.IsNotExist).
			// Runtime\Go\Os\IsExist reports whether $err says $name already exists.
			Bind("IsExist", os.IsExist).
			// Runtime\Go\Os\IsPermission reports whether $err says permission was refused.
			Bind("IsPermission", os.IsPermission).
			// Runtime\Go\Os\ErrNotExist is the error Stat answers for a name nothing is there for.
			Bind("ErrNotExist", os.ErrNotExist).
			// Runtime\Go\Os\ErrExist is the error that reports a name already exists.
			Bind("ErrExist", os.ErrExist).
			// Runtime\Go\Os\ErrPermission is the error that reports permission is refused.
			Bind("ErrPermission", os.ErrPermission).
			// Runtime\Go\Os\Stderr is the process standard error stream.
			Bind("Stderr", os.Stderr).
			// Runtime\Go\Os\Stdout is the process standard output stream.
			Bind("Stdout", os.Stdout).
			// Runtime\Go\Os\Stdin is the process standard input stream.
			Bind("Stdin", os.Stdin).
			// Runtime\Go\Os\Interrupt is the process's interrupt signal, Ctrl-C.
			Bind("Interrupt", os.Interrupt).
			// Runtime\Go\Os\ModeDir is the FileMode bit for a directory.
			Bind("ModeDir", os.ModeDir).
			// Runtime\Go\Os\ModeAppend is the FileMode bit for an append-only file.
			Bind("ModeAppend", os.ModeAppend).
			// Runtime\Go\Os\ModeExclusive is the FileMode bit for an exclusive-use file.
			Bind("ModeExclusive", os.ModeExclusive).
			// Runtime\Go\Os\ModeTemporary is the FileMode bit for a temporary file.
			Bind("ModeTemporary", os.ModeTemporary).
			// Runtime\Go\Os\ModeSymlink is the FileMode bit for a symbolic link.
			Bind("ModeSymlink", os.ModeSymlink).
			// Runtime\Go\Os\ModeDevice is the FileMode bit for a device file.
			Bind("ModeDevice", os.ModeDevice).
			// Runtime\Go\Os\ModeNamedPipe is the FileMode bit for a named pipe.
			Bind("ModeNamedPipe", os.ModeNamedPipe).
			// Runtime\Go\Os\ModeSocket is the FileMode bit for a Unix domain socket.
			Bind("ModeSocket", os.ModeSocket).
			// Runtime\Go\Os\ModeSetuid is the FileMode bit set when the setuid bit is set.
			Bind("ModeSetuid", os.ModeSetuid).
			// Runtime\Go\Os\ModeSetgid is the FileMode bit set when the setgid bit is set.
			Bind("ModeSetgid", os.ModeSetgid).
			// Runtime\Go\Os\ModeCharDevice is the FileMode bit set for a character device beside ModeDevice.
			Bind("ModeCharDevice", os.ModeCharDevice).
			// Runtime\Go\Os\ModeSticky is the FileMode bit set when the sticky bit is set.
			Bind("ModeSticky", os.ModeSticky).
			// Runtime\Go\Os\ModeIrregular is the FileMode bit for a file of no known type.
			Bind("ModeIrregular", os.ModeIrregular).
			// Runtime\Go\Os\ModeType is the mask of FileMode kind bits.
			Bind("ModeType", os.ModeType).
			// Runtime\Go\Os\ModePerm is the mask of Unix permission bits.
			Bind("ModePerm", os.ModePerm).
			Register(rt)
	})
}
