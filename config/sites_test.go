package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/config"
)

func writeSiteFile(t *testing.T, root, source string) {
	t.Helper()
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	filename := filepath.Join(root, config.VirtualHostConfigFile)
	if err := os.WriteFile(filename, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadSites(t *testing.T) {
	t.Parallel()

	t.Run("reads each site and its domain", func(t *testing.T) {
		t.Parallel()
		sites := filepath.Join(t.TempDir(), "sites")
		writeSiteFile(t, filepath.Join(sites, "shop"), "domain: shop.example.com\n")
		writeSiteFile(t, filepath.Join(sites, "blog"), "domain: blog.example.com\n")

		hosts, err := config.LoadSites(config.New(), sites)
		if err != nil {
			t.Fatal(err)
		}
		if len(hosts) != 2 {
			t.Fatalf("hosts = %d, want 2", len(hosts))
		}
		if hosts[0].Name() != "blog.example.com" || hosts[1].Name() != "shop.example.com" {
			t.Fatalf("domains = %q, %q", hosts[0].Name(), hosts[1].Name())
		}
		if !strings.HasSuffix(hosts[1].Root, filepath.Join("sites", "shop")) {
			t.Errorf("root = %q, want the site directory", hosts[1].Root)
		}
	})

	t.Run("a site without a domain fails", func(t *testing.T) {
		t.Parallel()
		sites := filepath.Join(t.TempDir(), "sites")
		writeSiteFile(t, filepath.Join(sites, "shop"), "routes:\n  enabled: false\n")

		_, err := config.LoadSites(config.New(), sites)
		if err == nil || !strings.Contains(err.Error(), "domain is required") {
			t.Fatalf("err = %v, want a required domain", err)
		}
	})

	t.Run("a site without a configuration file fails", func(t *testing.T) {
		t.Parallel()
		sites := filepath.Join(t.TempDir(), "sites")
		if err := os.MkdirAll(filepath.Join(sites, "shop"), 0o755); err != nil {
			t.Fatal(err)
		}

		_, err := config.LoadSites(config.New(), sites)
		if err == nil || !strings.Contains(err.Error(), config.VirtualHostConfigFile) {
			t.Fatalf("err = %v, want it to name the missing file", err)
		}
	})

	t.Run("a site cannot set the server block", func(t *testing.T) {
		t.Parallel()
		sites := filepath.Join(t.TempDir(), "sites")
		writeSiteFile(t, filepath.Join(sites, "shop"), "domain: shop.example.com\nserver:\n  addr: :0\n")

		_, err := config.LoadSites(config.New(), sites)
		if err == nil || !strings.Contains(err.Error(), "set by the operator") {
			t.Fatalf("err = %v, want the server block refused", err)
		}
	})

	t.Run("a missing sites directory is no sites", func(t *testing.T) {
		t.Parallel()
		hosts, err := config.LoadSites(config.New(), filepath.Join(t.TempDir(), "sites"))
		if err != nil {
			t.Fatal(err)
		}
		if len(hosts) != 0 {
			t.Fatalf("hosts = %d, want none", len(hosts))
		}
	})
}
