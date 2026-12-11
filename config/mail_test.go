package config_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/config"
	mail "github.com/titpetric/phpscript/stdlib/ps"
)

func TestMail_Validate(t *testing.T) {
	t.Parallel()
	good := mail.Config{Host: "mail.example.com", From: "noreply@example.com"}

	t.Run("every server is deliverable", func(t *testing.T) {
		servers := config.Mail{"default": good, "marketing": good}
		if err := servers.Check("phpscript.yml"); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("no servers configured", func(t *testing.T) {
		if err := (config.Mail{}).Check("phpscript.yml"); err != nil {
			t.Fatal(err)
		}
		if err := config.Mail(nil).Check("phpscript.yml"); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("the error names the file and the server", func(t *testing.T) {
		servers := config.Mail{"marketing": {From: "noreply@example.com"}}
		err := servers.Check("sites/one/phpscript.yml")
		if err == nil {
			t.Fatal("a server with no host validated")
		}
		if !strings.Contains(err.Error(), "sites/one/phpscript.yml") {
			t.Errorf("err = %q, want it to name the file", err.Error())
		}
		if !strings.Contains(err.Error(), "marketing") {
			t.Errorf("err = %q, want it to name the server", err.Error())
		}
	})

	t.Run("the first name in sorted order is reported", func(t *testing.T) {
		servers := config.Mail{
			"zulu":  {From: "noreply@example.com"},
			"alpha": {From: "noreply@example.com"},
			"mid":   good,
		}
		err := servers.Check("phpscript.yml")
		if err == nil {
			t.Fatal("two servers with no host validated")
		}
		if !strings.Contains(err.Error(), "alpha") {
			t.Errorf("err = %q, want it to name alpha", err.Error())
		}
	})
}

func TestValidateMailDeclaration(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name     string
		declared map[string]any
		want     string
	}{
		{
			name:     "no mail key",
			declared: map[string]any{"autoindex": true},
		},
		{
			name:     "mail is not a map",
			declared: map[string]any{"mail": "default"},
		},
		{
			name:     "named servers",
			declared: map[string]any{"mail": map[string]any{"default": map[string]any{"host": "mail.example.com"}}},
		},
		{
			name:     "a name with nothing under it",
			declared: map[string]any{"mail": map[string]any{"default": nil}},
		},
		{
			name:     "a flat block",
			declared: map[string]any{"mail": map[string]any{"host": "mail.example.com"}},
			want:     "mail.host is not a server name",
		},
		{
			name:     "a flat block naming a password",
			declared: map[string]any{"mail": map[string]any{"password": "secret"}},
			want:     "mail.password is not a server name",
		},
		{
			name:     "a server name holding a scalar",
			declared: map[string]any{"mail": map[string]any{"default": "mail.example.com"}},
			want:     "mail.default must name the settings of one server",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := config.CheckMailDeclaration("phpscript.yml", test.declared)
			if test.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil {
				t.Fatalf("%+v validated", test.declared)
			}
			if !strings.Contains(err.Error(), test.want) {
				t.Errorf("err = %q, want it to carry %q", err.Error(), test.want)
			}
			if !strings.Contains(err.Error(), "phpscript.yml") {
				t.Errorf("err = %q, want it to name the file", err.Error())
			}
		})
	}
}

func TestValidateMailDeclaration_flatKeyOrder(t *testing.T) {
	t.Parallel()
	declared := map[string]any{"mail": map[string]any{
		"password": "secret",
		"host":     "mail.example.com",
		"from":     "noreply@example.com",
	}}

	err := config.CheckMailDeclaration("phpscript.yml", declared)
	if err == nil {
		t.Fatal("a flat block validated")
	}
	if !strings.Contains(err.Error(), "mail.host") {
		t.Errorf("err = %q, want it to name mail.host", err.Error())
	}
}
