package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LoadSites reads every sites/<name>/phpscript.yml under dir and returns one entry per site.
func LoadSites(base Config, dir string) ([]VirtualHost, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("sites: %w", err)
	}

	var hosts []VirtualHost
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		root := filepath.Join(dir, entry.Name())
		info, err := os.Stat(root)
		if err != nil {
			return nil, fmt.Errorf("site %q: %w", entry.Name(), err)
		}
		if !info.IsDir() {
			continue
		}

		filename := filepath.Join(root, VirtualHostConfigFile)
		loaded, declared, err := Overlay(base, filename, tenantKeys, tenantKeysOwner)
		if err != nil {
			return nil, fmt.Errorf("site %q: %w", entry.Name(), err)
		}
		if !Declares(declared, "domain") || strings.TrimSpace(loaded.Domain) == "" {
			return nil, fmt.Errorf("site %q: %s: domain is required", entry.Name(), filename)
		}
		hosts = append(hosts, VirtualHost{Domain: loaded.Domain, Root: root})
	}

	sort.Slice(hosts, func(i, j int) bool { return hosts[i].Root < hosts[j].Root })
	return hosts, nil
}
