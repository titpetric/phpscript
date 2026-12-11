package config_test

import (
	"testing"

	"github.com/titpetric/phpscript/config"
)

func TestDefaultConfigServerBlock(t *testing.T) {
	t.Parallel()
	result := config.New()

	options, err := result.PlatformOptions()
	if err != nil {
		t.Fatal(err)
	}
	if options.ServerAddr != ":8080" {
		t.Errorf("addr = %q, want :8080", options.ServerAddr)
	}
	if !options.Telemetry.Enabled || options.Telemetry.Path != "/debug/oida" {
		t.Errorf("telemetry = %+v, want enabled on /debug/oida", options.Telemetry)
	}
	if options.Telemetry.ServiceName != "phpscript" {
		t.Errorf("service name = %q, want phpscript", options.Telemetry.ServiceName)
	}
}

func TestServerBlockConfiguresPlatformOptions(t *testing.T) {
	t.Parallel()
	result := config.New()
	source := []byte(`
server:
  addr: "127.0.0.1:9000"
  quiet: true
  modules: ["phpserver"]
telemetry:
  path: "/debug/service"
  ring_buffer_size: 10
`)
	if err := config.Unmarshal(source, &result); err != nil {
		t.Fatal(err)
	}

	options, err := result.PlatformOptions()
	if err != nil {
		t.Fatal(err)
	}
	if options.ServerAddr != "127.0.0.1:9000" || !options.Quiet {
		t.Errorf("addr = %q, quiet = %t", options.ServerAddr, options.Quiet)
	}
	if len(options.Modules) != 1 || options.Modules[0] != "phpserver" {
		t.Errorf("modules = %v", options.Modules)
	}
	if !options.Telemetry.Enabled || options.Telemetry.Path != "/debug/service" {
		t.Errorf("telemetry = %+v, want enabled on /debug/service", options.Telemetry)
	}
	if options.Telemetry.RingBufferSize != 10 {
		t.Errorf("ring_buffer_size = %d, want 10", options.Telemetry.RingBufferSize)
	}
	if options.Telemetry.ServiceName != "phpscript" || options.Telemetry.SampleRate != 100 {
		t.Errorf("service name = %q, sample rate = %v", options.Telemetry.ServiceName, options.Telemetry.SampleRate)
	}
}

func TestServer(t *testing.T) {
	t.Parallel()
	block := config.New().Server
	if block.Addr != ":8080" {
		t.Errorf("addr = %q, want :8080", block.Addr)
	}
	if block.Quiet || len(block.Modules) != 0 || block.PidFile != "" {
		t.Errorf("block = %+v, want quiet off, every module, no pid file", block)
	}
}

func TestServer_Options(t *testing.T) {
	t.Parallel()
	block := config.Server{
		Addr:    "127.0.0.1:9000",
		Quiet:   true,
		Modules: []string{"phpserver"},
		PidFile: "/run/phpscript.pid",
	}

	options := block.Options()
	if options.ServerAddr != block.Addr || !options.Quiet {
		t.Errorf("addr = %q, quiet = %t", options.ServerAddr, options.Quiet)
	}
	if len(options.Modules) != 1 || options.Modules[0] != "phpserver" {
		t.Errorf("modules = %v, want [phpserver]", options.Modules)
	}
	if options.PidFile != block.PidFile {
		t.Errorf("pid file = %q, want %q", options.PidFile, block.PidFile)
	}
	if options.Telemetry.Enabled {
		t.Error("the block configured a recorder")
	}
}

func TestNewTestConfig(t *testing.T) {
	t.Parallel()
	result := config.NewTestConfig()
	if result.Server.Addr != "127.0.0.1:0" || !result.Server.Quiet {
		t.Errorf("server = %+v", result.Server)
	}
	if result.Telemetry.Enabled {
		t.Error("telemetry records in tests")
	}
	if !result.Routes.Enabled {
		t.Error("annotated routes are disabled")
	}
}
