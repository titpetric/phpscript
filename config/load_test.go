package config_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/config"
)

func TestLoadConfig(t *testing.T) {
	t.Parallel()

	t.Run("built-in defaults", func(t *testing.T) {
		t.Parallel()
		config, err := config.Load("")
		if err != nil {
			t.Fatal(err)
		}
		if config.Runner.WorkDir != "." {
			t.Fatalf("runner work directory = %q", config.Runner.WorkDir)
		}
		if config.Flatstack.Enabled {
			t.Fatal("flatstack is enabled by default")
		}
		if !config.Routes.Enabled {
			t.Fatal("annotated routes are disabled by default")
		}
		if !config.Telemetry.Enabled {
			t.Fatal("telemetry is disabled by default")
		}
		if config.Server.Addr != ":8080" {
			t.Fatalf("server options = %+v", config.Server)
		}
		if config.Telemetry.Path != "/debug/oida" ||
			config.Telemetry.ServiceName != "phpscript" ||
			config.Telemetry.RingBufferSize != 200 ||
			config.Telemetry.TopRequests != 20 ||
			config.Telemetry.SampleRate != 100 ||
			!config.Telemetry.TrackMemoryUse {
			t.Fatalf("telemetry options = %+v", config.Telemetry)
		}
	})

	t.Run("a file overlays the defaults", func(t *testing.T) {
		t.Parallel()
		filename := filepath.Join(t.TempDir(), "config.yml")
		if err := os.WriteFile(filename, []byte(`
runner:
  work_dir: "app"
flatstack:
  enabled: true
routes:
  enabled: false
telemetry:
  enabled: false
env:
  - "PLATFORM_DB_APP=sqlite://app.db"
`), 0o600); err != nil {
			t.Fatal(err)
		}

		config, err := config.Load(filename)
		if err != nil {
			t.Fatal(err)
		}
		if config.Runner.WorkDir != "app" || !config.Flatstack.Enabled || config.Routes.Enabled || config.Telemetry.Enabled {
			t.Fatalf("config = %+v", config)
		}
		if !reflect.DeepEqual(config.Env, []string{"PLATFORM_DB_APP=sqlite://app.db"}) {
			t.Fatalf("env = %q", config.Env)
		}
	})

	t.Run("the root file holds no virtual hosts", func(t *testing.T) {
		t.Parallel()
		filename := filepath.Join(t.TempDir(), "phpscript.yml")
		if err := os.WriteFile(filename, []byte("virtualhost:\n  - domain: shop.test\n    root: shop\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		_, err := config.Load(filename)
		if err == nil || !strings.Contains(err.Error(), "sites/<name>/phpscript.yml") {
			t.Fatalf("err = %v, want the root file refused", err)
		}
	})

	t.Run("the root file holds no domain", func(t *testing.T) {
		t.Parallel()
		filename := filepath.Join(t.TempDir(), "phpscript.yml")
		if err := os.WriteFile(filename, []byte("domain: shop.test\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		_, err := config.Load(filename)
		if err == nil || !strings.Contains(err.Error(), "sites/<name>/phpscript.yml") {
			t.Fatalf("err = %v, want the domain refused", err)
		}
	})

	t.Run("disk telemetry", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		filename := filepath.Join(t.TempDir(), "config.yml")
		if err := os.WriteFile(filename, []byte(`
telemetry:
  enabled: true
  driver: disk
  storage_path: `+dir+`
`), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, err := config.Load(filename)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Telemetry.Driver != "disk" || cfg.Telemetry.StoragePath != dir {
			t.Fatalf("telemetry storage = %+v", cfg.Telemetry)
		}
		opts, err := cfg.Telemetry.Resolved()
		if err != nil {
			t.Fatal(err)
		}
		if opts.Storage == nil {
			t.Fatal("disk storage not applied")
		}
	})
}
