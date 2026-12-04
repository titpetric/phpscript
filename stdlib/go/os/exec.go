package os

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	goexec "os/exec"
	"time"
)

// execTimeout bounds one Exec call; a command that runs past it is killed.
const execTimeout = 30 * time.Second

// Exec runs name with args, without a shell, and returns its stdout, stderr and exit code.
//
// The call answers an error only when the process cannot start or the runtime
// kills it at the timeout. A command that exits non-zero is a result: the code
// carries the status, so a script reads stderr and keeps going.
func Exec(name string, args ...string) (map[string]any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), execTimeout)
	defer cancel()
	cmd := goexec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	result := func(code int) map[string]any {
		return map[string]any{"stdout": stdout.String(), "stderr": stderr.String(), "code": int64(code)}
	}
	err := cmd.Run()
	if err == nil {
		return result(0), nil
	}
	var exit *goexec.ExitError
	if errors.As(err, &exit) {
		return result(exit.ExitCode()), nil
	}
	return nil, fmt.Errorf("os.Exec %q: %w", name, err)
}
