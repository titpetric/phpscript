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
			// Runtime\Go\Os\ReadFile reads and returns the contents of $name.
			Bind("ReadFile", os.ReadFile).
			// Runtime\Go\Os\WriteFile writes $data to $name, creating it with $perm as needed.
			Bind("WriteFile", os.WriteFile).
			// Runtime\Go\Os\Open opens $name for reading.
			Bind("Open", os.Open).
			// Runtime\Go\Os\OpenFile opens $name with $flag and $perm.
			Bind("OpenFile", os.OpenFile).
			// Runtime\Go\Os\Create creates or truncates $name for writing.
			Bind("Create", os.Create).
			// Runtime\Go\Os\CreateTemp creates a new temporary file in $dir whose name begins with $pattern.
			Bind("CreateTemp", os.CreateTemp).
			// Runtime\Go\Os\ReadDir reads the named directory and returns its entries sorted by filename.
			Bind("ReadDir", os.ReadDir).
			// Runtime\Go\Os\Mkdir creates $name with $perm.
			Bind("Mkdir", os.Mkdir).
			// Runtime\Go\Os\MkdirAll creates $path and every missing parent with $perm.
			Bind("MkdirAll", os.MkdirAll).
			// Runtime\Go\Os\MkdirTemp creates a new temporary directory in $dir whose name begins with $pattern.
			Bind("MkdirTemp", os.MkdirTemp).
			// Runtime\Go\Os\Remove removes $name, or an empty directory.
			Bind("Remove", os.Remove).
			// Runtime\Go\Os\RemoveAll removes $path and everything below it.
			Bind("RemoveAll", os.RemoveAll).
			// Runtime\Go\Os\Rename renames $oldpath to $newpath.
			Bind("Rename", os.Rename).
			// Runtime\Go\Os\Readlink returns the target of the symlink $name.
			Bind("Readlink", os.Readlink).
			// Runtime\Go\Os\Symlink creates a symlink at $newname pointing to $oldname.
			Bind("Symlink", os.Symlink).
			// Runtime\Go\Os\Chmod changes the mode of $name to $mode.
			Bind("Chmod", os.Chmod).
			// Runtime\Go\Os\Chown changes the uid and gid of $name.
			Bind("Chown", os.Chown).
			// Runtime\Go\Os\Lchown changes the uid and gid of the link $name itself.
			Bind("Lchown", os.Lchown).
			// Runtime\Go\Os\Truncate changes the size of $name to $size bytes.
			Bind("Truncate", os.Truncate).
			// Runtime\Go\Os\Chtimes changes the access and modification times of $name.
			Bind("Chtimes", os.Chtimes).
			// Runtime\Go\Os\Link creates $newname as a hard link to $oldname.
			Bind("Link", os.Link).
			// Runtime\Go\Os\Getwd returns the current working directory.
			Bind("Getwd", os.Getwd).
			// Runtime\Go\Os\Chdir changes the current working directory to $dir.
			Bind("Chdir", os.Chdir).
			// Runtime\Go\Os\Setenv sets the environment variable $key to $value.
			Bind("Setenv", os.Setenv).
			// Runtime\Go\Os\Unsetenv removes the environment variable $key.
			Bind("Unsetenv", os.Unsetenv).
			// Runtime\Go\Os\Clearenv removes every environment variable.
			Bind("Clearenv", os.Clearenv).
			// Runtime\Go\Os\Environ returns the environment as a slice of key=value strings.
			Bind("Environ", os.Environ).
			// Runtime\Go\Os\ExpandEnv replaces variable references in $s with environment values.
			Bind("ExpandEnv", os.ExpandEnv).
			// Runtime\Go\Os\Executable returns the path of the executable that started the process.
			Bind("Executable", os.Executable).
			// Runtime\Go\Os\Hostname returns the host name.
			Bind("Hostname", os.Hostname).
			// Runtime\Go\Os\Getpid returns the process id.
			Bind("Getpid", os.Getpid).
			// Runtime\Go\Os\Getppid returns the parent process id.
			Bind("Getppid", os.Getppid).
			// Runtime\Go\Os\Getuid returns the caller's user id.
			Bind("Getuid", os.Getuid).
			// Runtime\Go\Os\Geteuid returns the caller's effective user id.
			Bind("Geteuid", os.Geteuid).
			// Runtime\Go\Os\Getgid returns the caller's group id.
			Bind("Getgid", os.Getgid).
			// Runtime\Go\Os\Getegid returns the caller's effective group id.
			Bind("Getegid", os.Getegid).
			// Runtime\Go\Os\Getgroups returns the caller's supplementary group ids.
			Bind("Getgroups", os.Getgroups).
			// Runtime\Go\Os\Getpagesize returns the system memory page size.
			Bind("Getpagesize", os.Getpagesize).
			// Runtime\Go\Os\IsPathSeparator reports whether $c is a path separator.
			Bind("IsPathSeparator", os.IsPathSeparator).
			// Runtime\Go\Os\IsTimeout reports whether $err says a call timed out.
			Bind("IsTimeout", os.IsTimeout).
			// Runtime\Go\Os\TempDir returns the default directory for temporary files.
			Bind("TempDir", os.TempDir).
			// Runtime\Go\Os\UserHomeDir returns the current user's home directory.
			Bind("UserHomeDir", os.UserHomeDir).
			// Runtime\Go\Os\UserCacheDir returns the default root directory for user-specific cached data.
			Bind("UserCacheDir", os.UserCacheDir).
			// Runtime\Go\Os\UserConfigDir returns the default root directory for user-specific configuration.
			Bind("UserConfigDir", os.UserConfigDir).
			// Runtime\Go\Os\DirFS returns a filesystem rooted at $dir.
			Bind("DirFS", os.DirFS).
			// Runtime\Go\Os\OpenInRoot opens $name below the directory $dir without climbing out.
			Bind("OpenInRoot", os.OpenInRoot).
			// Runtime\Go\Os\DevNull is the null device path.
			Bind("DevNull", os.DevNull).
			// Runtime\Go\Os\PathSeparator is the path separator character.
			Bind("PathSeparator", os.PathSeparator).
			// Runtime\Go\Os\PathListSeparator is the path list separator character.
			Bind("PathListSeparator", os.PathListSeparator).
			// Runtime\Go\Os\Args holds the command-line arguments.
			Bind("Args", os.Args).
			// Runtime\Go\Os\ErrClosed reports an operation on a closed file.
			Bind("ErrClosed", os.ErrClosed).
			// Runtime\Go\Os\ErrInvalid reports an invalid argument.
			Bind("ErrInvalid", os.ErrInvalid).
			// Runtime\Go\Os\ErrNoDeadline reports a file kind that does not support deadlines.
			Bind("ErrNoDeadline", os.ErrNoDeadline).
			// Runtime\Go\Os\ErrDeadlineExceeded reports an i/o timeout.
			Bind("ErrDeadlineExceeded", os.ErrDeadlineExceeded).
			// Runtime\Go\Os\ErrProcessDone reports an already finished process.
			Bind("ErrProcessDone", os.ErrProcessDone).
			// Runtime\Go\Os\O_RDONLY opens a file read-only.
			Bind("O_RDONLY", os.O_RDONLY).
			// Runtime\Go\Os\O_WRONLY opens a file write-only.
			Bind("O_WRONLY", os.O_WRONLY).
			// Runtime\Go\Os\O_RDWR opens a file read-write.
			Bind("O_RDWR", os.O_RDWR).
			// Runtime\Go\Os\O_APPEND appends data to a file when writing.
			Bind("O_APPEND", os.O_APPEND).
			// Runtime\Go\Os\O_CREATE creates a file when absent.
			Bind("O_CREATE", os.O_CREATE).
			// Runtime\Go\Os\O_EXCL fails with O_CREATE when the file exists.
			Bind("O_EXCL", os.O_EXCL).
			// Runtime\Go\Os\O_SYNC opens a file for synchronous i/o.
			Bind("O_SYNC", os.O_SYNC).
			// Runtime\Go\Os\O_TRUNC truncates a regular writable file on open.
			Bind("O_TRUNC", os.O_TRUNC).
			// Runtime\Go\Os\SEEK_SET seeks from the origin.
			Bind("SEEK_SET", os.SEEK_SET).
			// Runtime\Go\Os\SEEK_CUR seeks from the current offset.
			Bind("SEEK_CUR", os.SEEK_CUR).
			// Runtime\Go\Os\SEEK_END seeks from the end.
			Bind("SEEK_END", os.SEEK_END).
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
