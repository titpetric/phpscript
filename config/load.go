package config

import (
	"fmt"
	"os"
)

// Load reads filename on top of the embedded defaults, through the same overlay a virtual host or a test suite gets. An empty filename is the defaults alone.
func Load(filename string) (Config, error) {
	base := New()
	if filename == "" {
		return base, nil
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return base, fmt.Errorf("read config %q: %w", filename, err)
	}

	// The overlay leaves every key to the operator: server and virtualhost are
	// theirs to set, and a site may set neither.
	result, declared, err := OverlayBytes(base, filename, data, nil, "")
	if err != nil {
		return base, err
	}
	if Declares(declared, "virtualhost") {
		return base, fmt.Errorf("%s: virtualhost is read from sites/<name>/phpscript.yml", filename)
	}
	if Declares(declared, "domain") {
		return base, fmt.Errorf("%s: domain belongs in sites/<name>/phpscript.yml", filename)
	}
	if err := result.Mail.Check(filename); err != nil {
		return base, err
	}
	return result, nil
}
