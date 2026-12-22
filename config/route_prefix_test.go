package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/config"
)

func writeRouteChild(t *testing.T, dir, name, source string) string {
	t.Helper()
	root := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Join(root, "public"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, config.VirtualHostConfigFile), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestLoadRoutePrefixes(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	root := writeRouteChild(t, dir, "demo", "server:\n  route_prefix: apps/demo/\n")
	writeRouteChild(t, dir, "listener", "server:\n  addr: :9999\n")
	writeRouteChild(t, dir, "plain", "routes:\n  enabled: true\n")

	hosts, err := config.LoadRoutePrefixes(config.New(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(hosts) != 1 {
		t.Fatalf("hosts = %+v, want one route prefix", hosts)
	}
	if hosts[0].Root != root {
		t.Errorf("root = %q, want %q", hosts[0].Root, root)
	}
	if hosts[0].RoutePrefix != "/apps/demo" {
		t.Errorf("route prefix = %q, want /apps/demo", hosts[0].RoutePrefix)
	}
	if hosts[0].Name() != "/apps/demo" {
		t.Errorf("name = %q, want /apps/demo", hosts[0].Name())
	}
}

func TestLoadSitesAcceptsRoutePrefix(t *testing.T) {
	t.Parallel()

	sites := filepath.Join(t.TempDir(), "sites")
	writeRouteChild(t, sites, "demo", "server:\n  route_prefix: /demo\n")

	hosts, err := config.LoadSites(config.New(), sites)
	if err != nil {
		t.Fatal(err)
	}
	if len(hosts) != 1 || hosts[0].RoutePrefix != "/demo" {
		t.Fatalf("hosts = %+v, want one /demo prefix", hosts)
	}
}

func TestRoutePrefixValidation(t *testing.T) {
	t.Parallel()

	t.Run("duplicate prefix fails", func(t *testing.T) {
		t.Parallel()
		result := config.New()
		result.VirtualHost = []config.VirtualHost{
			{RoutePrefix: "/demo", Root: writeSite(t, "routes:\n  enabled: true\n")},
			{RoutePrefix: "/demo", Root: writeSite(t, "routes:\n  enabled: true\n")},
		}
		err := result.CheckVirtualHosts()
		if err == nil || !strings.Contains(err.Error(), "configured twice") {
			t.Fatalf("err = %v, want a duplicate prefix", err)
		}
	})

	t.Run("domain and prefix on one entry fails", func(t *testing.T) {
		t.Parallel()
		result := config.New()
		result.VirtualHost = []config.VirtualHost{
			{Domain: "demo.test", RoutePrefix: "/demo", Root: writeSite(t, "routes:\n  enabled: true\n")},
		}
		err := result.CheckVirtualHosts()
		if err == nil || !strings.Contains(err.Error(), "not both") {
			t.Fatalf("err = %v, want the mixed entry refused", err)
		}
	})

	t.Run("mixing domain and prefix entries fails", func(t *testing.T) {
		t.Parallel()
		result := config.New()
		result.VirtualHost = []config.VirtualHost{
			{Domain: "demo.test", Root: writeSite(t, "routes:\n  enabled: true\n")},
			{RoutePrefix: "/demo", Root: writeSite(t, "routes:\n  enabled: true\n")},
		}
		err := result.CheckVirtualHosts()
		if err == nil || !strings.Contains(err.Error(), "cannot mix") {
			t.Fatalf("err = %v, want mixing refused", err)
		}
	})

	t.Run("a prefix entry needs no domain or root document", func(t *testing.T) {
		t.Parallel()
		result := config.New()
		result.VirtualHost = []config.VirtualHost{
			{RoutePrefix: "/demo", Root: writeSite(t, "routes:\n  enabled: true\n")},
		}
		if err := result.Check("phpscript.yml", t.TempDir()); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("a site file may set route_prefix", func(t *testing.T) {
		t.Parallel()
		root := writeSite(t, "server:\n  route_prefix: /demo\n")
		host := config.VirtualHost{RoutePrefix: "/demo", Root: root}
		if _, err := host.Load(config.New()); err != nil {
			t.Fatal(err)
		}
	})
}
