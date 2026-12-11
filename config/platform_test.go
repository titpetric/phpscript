package config_test

import (
	"testing"

	"github.com/titpetric/phpscript/config"
)

func TestPlatformOptions(t *testing.T) {
	t.Parallel()
	result := config.New()
	result.Server.Addr = "127.0.0.1:8080"

	var options *config.PlatformOptions
	options, err := result.PlatformOptions()
	if err != nil {
		t.Fatal(err)
	}
	if options.ServerAddr != "127.0.0.1:8080" {
		t.Errorf("ServerAddr = %q, want the address the block names", options.ServerAddr)
	}
}

func TestPlatformOptionsCarryStorage(t *testing.T) {
	t.Parallel()
	result := config.New()
	result.Telemetry.Driver = "disk"
	result.Telemetry.StoragePath = t.TempDir()

	options, err := result.PlatformOptions()
	if err != nil {
		t.Fatal(err)
	}
	if options.Telemetry.Storage == nil {
		t.Fatal("disk storage did not reach the platform options")
	}
}

func TestPlatformOptionsRejectAnUnknownDriver(t *testing.T) {
	t.Parallel()
	result := config.New()
	result.Telemetry.Driver = "s3"

	if _, err := result.PlatformOptions(); err == nil {
		t.Fatal("an unknown driver started the server")
	}
}
