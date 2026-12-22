package server

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/titpetric/phpscript/config"
)

// ErrReported ends the process non-zero without a second report: -t and -s
// have already printed what failed in their own words.
var ErrReported = errors.New("reported")

// Check is `phpscript -t`: it reports whatever would stop a server starting under filename, writes a verdict, and starts nothing.
func Check(filename, root string, out, errOut io.Writer) error {
	if filename == "" {
		candidate := filepath.Join(rootDir(root), config.VirtualHostConfigFile)
		if _, err := os.Stat(candidate); err == nil {
			filename = candidate
		}
	}
	name := configName(filename)

	appConfig, err := config.Load(filename)
	discovered := false
	if err == nil {
		appConfig, discovered, err = withSites(appConfig, filename, root)
	}
	if err == nil {
		err = appConfig.Check(name, checkedRoot(appConfig, filename, root, discovered))
	}
	if err != nil {
		fmt.Fprintln(errOut, err)
		fmt.Fprintf(errOut, "%s: failed\n", name)
		return ErrReported
	}

	fmt.Fprintf(out, "%s: ok\n", name)
	return nil
}

func rootDir(root string) string {
	if root == "" {
		return "."
	}
	return root
}

func checkedRoot(appConfig config.Config, filename, root string, discovered bool) string {
	if len(appConfig.VirtualHost) > 0 && !appConfig.HasRoutePrefixes() {
		if root != "" && rootIsHost(filename, root, discovered) {
			return ""
		}
		return root
	}
	if root != "" {
		return root
	}
	if filename != "" {
		return filepath.Dir(filename)
	}
	return "."
}

func configName(filename string) string {
	if filename == "" {
		return "built-in defaults"
	}
	return filename
}

func rootArg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}
