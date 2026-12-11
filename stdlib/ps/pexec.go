// Package pexec exposes process execution to PHP: the ref.exec.php functions
// that run a command through the shell, the quoting pair, and posix_getpid and
// getmypid, which name the running process.
//
// Running a command leaves the fs.FS sandbox behind. A process reads and
// writes with the permissions of the user running the server; writable_paths
// does not reach that process. A host that runs untrusted scripts mounts
// without this package, stdlib.Mount(rt, stdlib.Secure). The runtime says where
// a command starts: the working directory chdir() moved, resolved onto the host.
package ps

import (
	"os"

	"github.com/titpetric/phpscript/runner"
)

// RegisterPExec registers the process bindings in the Exec profile area.
func RegisterPExec(rt *runner.Runtime) {
	RegisterPExecRoot(rt, "")
}

// RegisterPExecRoot installs the process bindings rooted at dir.
func RegisterPExecRoot(rt *runner.Runtime, dir string) {
	r := pExecRoot{rt: rt, dir: dir}

	registerExec(rt, r)
	registerEscape(rt)
	registerProcess(rt)
}

// root is the directory a command starts in, read fresh each call because chdir moves it.
type pExecRoot struct {
	rt  *runner.Runtime
	dir string
}

func registerProcess(rt *runner.Runtime) {
	pid := func() int64 { return int64(os.Getpid()) }

	// posix_getpid returns the process id of the running interpreter.
	rt.RegisterFunc("posix_getpid", pid)

	// getmypid returns the process id of the running interpreter, the core spelling of posix_getpid.
	rt.RegisterFunc("getmypid", pid)
}
