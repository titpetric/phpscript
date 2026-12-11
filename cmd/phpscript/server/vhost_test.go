package server_test

import (
	"context"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/cmd/phpscript/server"
	"github.com/titpetric/phpscript/config"
	"github.com/titpetric/phpscript/internal/flags"
)

func TestVirtualHostRejectsARootOnTheCommandLine(t *testing.T) {
	appConfig := config.NewTestConfig()
	appConfig.VirtualHost = []config.VirtualHost{
		{Domain: "shop.example.com", Root: t.TempDir()},
		{Domain: "blog.example.com", Root: t.TempDir()},
	}

	err := pkg.Run(context.Background(), []string{"."}, appConfig, &flags.Options{})
	if err == nil || !strings.Contains(err.Error(), "no virtual host to belong to") {
		t.Fatalf("err = %v, want the command line root to be rejected", err)
	}
}
