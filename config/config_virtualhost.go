package config

import (
	"fmt"
	"os"
	stdpath "path"
	"path/filepath"
	"strings"
)

// VirtualHostConfigFile is the application-root file configuring the virtual host rooted there.
const VirtualHostConfigFile = "phpscript.yml"

// tenantKeys lists the keys a site may not set in its configuration file.
var tenantKeys = []string{"server", "virtualhost"}

// allowedServerKeys are the server keys an application tree may set itself.
var allowedServerKeys = map[string]bool{"route_prefix": true}

// tenantKeysOwner is the clause docs/configuration.md records verbatim after a rejected key.
const tenantKeysOwner = "is set by the operator, not by the site"

// VirtualHost routes a set of domains to an application root. LoadSites builds
// each entry from sites/<name>/phpscript.yml over the operator's root file.
type VirtualHost struct {
	// Domain is the Host headers this site answers for, separated by spaces.
	// Every name reaches the same site: one application root, one
	// configuration, one set of connections, one recorder, no matter which
	// name a request uses. The usual case is a bare domain and its www form,
	// "example.com www.example.com".
	//
	// The first name is the site's own, the name every error uses for it.
	Domain string `yaml:"domain"`

	// RoutePrefix mounts the site at a URL prefix on the main server instead
	// of selecting it by Host. At most one of Domain and RoutePrefix is set.
	RoutePrefix string `yaml:"route_prefix"`

	// Root is the site's application root, its folder under sites/.
	Root string `yaml:"root"`

	// DocumentRoot is the directory under Root served over HTTP. The default
	// is public and rarely needs setting. The key covers a site whose tree
	// already names that directory something else.
	DocumentRoot string `yaml:"document_root"`
}

// Normalize rewrites Domain as the list Domains returns and cleans RoutePrefix.
func (v VirtualHost) Normalize() VirtualHost {
	v.Domain = strings.Join(v.Domains(), " ")
	v.RoutePrefix = normalizeRoutePrefix(v.RoutePrefix)
	return v
}

func normalizeRoutePrefix(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return ""
	}
	if !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}
	prefix = stdpath.Clean(prefix)
	if prefix == "." {
		return "/"
	}
	return prefix
}

// Domains returns every name this entry answers for, in the order Domain lists them, lowercased and without a trailing dot. A Host header then compares equal to a configured name.
func (v VirtualHost) Domains() []string {
	fields := strings.Fields(v.Domain)
	domains := make([]string, 0, len(fields))
	for _, field := range fields {
		if domain := normalizeDomain(field); domain != "" {
			domains = append(domains, domain)
		}
	}
	return domains
}

// Name returns the entry's first domain, its route prefix, or "" for an entry naming neither.
func (v VirtualHost) Name() string {
	domains := v.Domains()
	if len(domains) > 0 {
		return domains[0]
	}
	return v.RoutePrefix
}

func normalizeDomain(domain string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(domain)), ".")
}

// Load reads Root/phpscript.yml over base, with the document root resolved.
func (v VirtualHost) Load(base Config) (Config, error) {
	result, _, err := v.load(base)
	return result, err
}

func (v VirtualHost) load(base Config) (Config, map[string]any, error) {
	filename := filepath.Join(v.Root, VirtualHostConfigFile)
	name := v.Name()

	// A missing file is an error; the operator's defaults never fill in.
	// The file is the site's contract. A site served under settings it did not
	// write is the failure mode worth avoiding.
	result, declared, err := Overlay(base, filename, []string{"virtualhost"}, tenantKeysOwner)
	if err != nil {
		return base, declared, fmt.Errorf("virtualhost %q: %w", name, err)
	}
	if err := checkSiteServer(declared, filename); err != nil {
		return base, declared, fmt.Errorf("virtualhost %q: %w", name, err)
	}

	// Belt and braces over the rejection Overlay made: whatever the file
	// contained, the server block is the operator's. A site holds no sites.
	result.Server = base.Server
	result.VirtualHost = nil

	// The operator's entry wins: the location of a site on disk is the
	// operator's call. public is the default and `config.yml` sets the key.
	// The literal here only covers a Config assembled in Go without the file.
	documentRoot := v.DocumentRoot
	if documentRoot == "" {
		documentRoot = result.DocumentRoot
	}
	if documentRoot == "" {
		documentRoot = "public"
	}
	result.DocumentRoot = documentRoot

	return result, declared, nil
}

// checkSiteServer allows a tree to name its route_prefix and refuses the rest of the server block.
func checkSiteServer(declared map[string]any, filename string) error {
	value, ok := declared["server"]
	if !ok {
		return nil
	}
	fields, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("%s: %q %s", filename, "server", tenantKeysOwner)
	}
	for key := range fields {
		if !allowedServerKeys[key] {
			return fmt.Errorf("%s: %q %s", filename, "server", tenantKeysOwner)
		}
	}
	return nil
}

// routePrefix returns the normalized prefix the tree declares under server.
func routePrefix(declared map[string]any, loaded Config) string {
	if !Declares(declared, "server", "route_prefix") {
		return ""
	}
	return normalizeRoutePrefix(loaded.Server.RoutePrefix)
}

// HasRoutePrefixes reports whether any entry is mounted on a URL prefix.
func (c Config) HasRoutePrefixes() bool {
	for _, host := range c.VirtualHost {
		if normalizeRoutePrefix(host.RoutePrefix) != "" {
			return true
		}
	}
	return false
}

// HasDomainHosts reports whether any entry is selected by Host.
func (c Config) HasDomainHosts() bool {
	for _, host := range c.VirtualHost {
		if len(host.Domains()) > 0 {
			return true
		}
	}
	return false
}

// CheckVirtualHosts checks the whole list before the server builds any site.
func (c Config) CheckVirtualHosts() error {
	if len(c.VirtualHost) == 0 {
		return nil
	}

	domains := make(map[string]bool, len(c.VirtualHost))
	prefixes := make(map[string]bool, len(c.VirtualHost))
	storagePaths := make(map[string]string, len(c.VirtualHost))
	hasDomains := false
	hasPrefixes := false

	for _, host := range c.VirtualHost {
		host = host.Normalize()
		name := host.Name()
		if name == "" {
			return fmt.Errorf("virtualhost: domain is required when server.route_prefix is empty")
		}
		if len(host.Domains()) > 0 && host.RoutePrefix != "" {
			return fmt.Errorf("virtualhost %q: set domain or server.route_prefix, not both", name)
		}
		if len(host.Domains()) > 0 {
			hasDomains = true
		}
		if host.RoutePrefix != "" {
			hasPrefixes = true
			if prefixes[host.RoutePrefix] {
				return fmt.Errorf("virtualhost %q: server.route_prefix %q is configured twice", name, host.RoutePrefix)
			}
			prefixes[host.RoutePrefix] = true
		}
		// Every name in the list is a name like any other. Two entries cannot
		// claim the same name, and an entry cannot list a name twice. The mux
		// holds one handler per name; the second would win silently.
		for _, domain := range host.Domains() {
			if domains[domain] {
				return fmt.Errorf("virtualhost %q: domain %q is configured twice", name, domain)
			}
			domains[domain] = true
		}

		if host.Root == "" {
			return fmt.Errorf("virtualhost %q: root is required", name)
		}
		if err := statDir(host.Root); err != nil {
			return fmt.Errorf("virtualhost %q: root: %w", name, err)
		}

		loaded, declared, err := host.load(c)
		if err != nil {
			return err
		}

		if err := statDir(filepath.Join(host.Root, loaded.DocumentRoot)); err != nil {
			return fmt.Errorf("virtualhost %q: document root: %w", name, err)
		}

		// A server the site got wrong fails startup and not the first
		// delivery, which on a site whose only sender is a @schedule job is
		// the middle of the night on a path nobody watches.
		if err := loaded.Mail.Check(filepath.Join(host.Root, VirtualHostConfigFile)); err != nil {
			return fmt.Errorf("virtualhost %q: %w", name, err)
		}

		// The site's own runner block, the same way: a trace level spelled
		// wrong in a site's phpscript.yml would otherwise read as the default
		// and the server would instrument the site at a level nobody wrote.
		if err := loaded.Runner.Check(); err != nil {
			return fmt.Errorf("virtualhost %q: %w", name, err)
		}

		if strings.EqualFold(strings.TrimSpace(loaded.Telemetry.Driver), "disk") {
			path := loaded.Telemetry.StoragePath
			if other, ok := storagePaths[path]; ok {
				return fmt.Errorf("virtualhost %q: telemetry storage_path %q is already used by %q", name, path, other)
			}
			storagePaths[path] = name
		}

		// The platform mounts its dashboard on the root router, which shadows
		// that path prefix on every host. A site naming the same path gets a
		// dashboard nothing can reach. A site naming no path gets none. This
		// check passes it over.
		if c.Telemetry.Enabled && Declares(declared, "telemetry", "path") && loaded.Telemetry.Path == c.Telemetry.Path {
			return fmt.Errorf("virtualhost %q: telemetry path %q is the path the server mounts its own dashboard on", name, loaded.Telemetry.Path)
		}
	}

	if hasDomains && hasPrefixes {
		return fmt.Errorf("virtualhost: cannot mix domain and server.route_prefix entries")
	}
	return nil
}

// CheckRoot checks a single application root the way CheckVirtualHosts checks an entry. fs.Sub does not stat. A missing document root is otherwise a 404 response on the first request.
func (c Config) CheckRoot(root string) error {
	if err := statDir(root); err != nil {
		return fmt.Errorf("root: %w", err)
	}

	documentRoot := c.DocumentRoot
	if documentRoot == "" {
		documentRoot = "public"
	}
	if err := statDir(filepath.Join(root, documentRoot)); err != nil {
		return fmt.Errorf("document root: %w", err)
	}
	return nil
}

func statDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}
	return nil
}
