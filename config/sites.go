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
		host, err := loadSite(base, root, entry.Name(), true)
		if err != nil {
			return nil, err
		}
		hosts = append(hosts, host)
	}

	sort.Slice(hosts, func(i, j int) bool { return hosts[i].Root < hosts[j].Root })
	return hosts, nil
}

// LoadRoutePrefixes reads immediate child trees whose phpscript.yml declares server.route_prefix.
func LoadRoutePrefixes(base Config, dir string) ([]VirtualHost, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("route prefixes: %w", err)
	}

	var hosts []VirtualHost
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") || !entry.IsDir() {
			continue
		}
		root := filepath.Join(dir, entry.Name())
		filename := filepath.Join(root, VirtualHostConfigFile)
		data, err := os.ReadFile(filename)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("site %q: %w", entry.Name(), err)
		}
		var declared map[string]any
		if err := Unmarshal(data, &declared); err != nil {
			return nil, fmt.Errorf("site %q: %w", entry.Name(), err)
		}
		if !Declares(declared, "server", "route_prefix") {
			continue
		}
		host, err := loadSite(base, root, entry.Name(), false)
		if err != nil {
			return nil, err
		}
		if host.RoutePrefix == "" {
			continue
		}
		hosts = append(hosts, host)
	}

	sort.Slice(hosts, func(i, j int) bool { return hosts[i].Root < hosts[j].Root })
	return hosts, nil
}

func loadSite(base Config, root, label string, requireTarget bool) (VirtualHost, error) {
	filename := filepath.Join(root, VirtualHostConfigFile)
	loaded, declared, err := Overlay(base, filename, []string{"virtualhost"}, tenantKeysOwner)
	if err != nil {
		return VirtualHost{}, fmt.Errorf("site %q: %w", label, err)
	}
	if err := checkSiteServer(declared, filename); err != nil {
		return VirtualHost{}, fmt.Errorf("site %q: %w", label, err)
	}
	domain := strings.TrimSpace(loaded.Domain)
	prefix := routePrefix(declared, loaded)
	if domain == "" && prefix == "" {
		if requireTarget {
			return VirtualHost{}, fmt.Errorf("site %q: %s: domain is required when server.route_prefix is empty", label, filename)
		}
		return VirtualHost{}, nil
	}
	if domain != "" && prefix != "" {
		return VirtualHost{}, fmt.Errorf("site %q: %s: set domain or server.route_prefix, not both", label, filename)
	}
	return VirtualHost{Domain: domain, RoutePrefix: prefix, Root: root}, nil
}
