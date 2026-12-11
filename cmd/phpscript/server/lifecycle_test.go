package server_test

import (
	"context"
	"testing"
	"testing/fstest"

	pkg "github.com/titpetric/phpscript/cmd/phpscript/server"
	"github.com/titpetric/phpscript/runner"
)

func TestZeroModuleAnswersEveryHook(t *testing.T) {
	t.Parallel()
	var module pkg.ZeroModule
	if module.Name() != "" {
		t.Errorf("Name = %q, want the empty name", module.Name())
	}
	if err := module.Start(context.Background()); err != nil {
		t.Errorf("Start = %v, want nil", err)
	}
	if err := module.Stop(context.Background()); err != nil {
		t.Errorf("Stop = %v, want nil", err)
	}
}

func TestModuleIsALifecycleModule(t *testing.T) {
	t.Parallel()
	module, err := pkg.NewModule(writeTree(t, fstest.MapFS{
		"public/index.php": {Data: []byte(`<?php echo "home";`)},
	}), pkg.DefaultDocumentRoot, runner.Options{}, false, false)
	if err != nil {
		t.Fatal(err)
	}
	var lifecycle pkg.LifecycleModule = module
	if lifecycle.Name() != "phpserver" {
		t.Errorf("Name = %q, want phpserver", lifecycle.Name())
	}
	if err := lifecycle.Start(context.Background()); err != nil {
		t.Errorf("Start = %v, want nil", err)
	}
	if err := lifecycle.Stop(context.Background()); err != nil {
		t.Errorf("Stop = %v, want nil", err)
	}
}

func TestPlatformAliases(t *testing.T) {
	t.Parallel()
	var (
		router  pkg.Router
		service *pkg.Service
		logger  pkg.Logger
		manager *pkg.Manager
	)
	if router != nil || service != nil || logger != nil || manager != nil {
		t.Fatal("the zero value of every platform alias is nil")
	}
}
