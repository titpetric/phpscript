package mail_test

import (
	"fmt"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/stdlib/ps/mail"
)

// TestConfig covers the checks that fail a command at startup, ahead of a
// delivery hours later, and the redacted rendering a log line reads.
func TestConfig(t *testing.T) {
	t.Run("validate", func(t *testing.T) {
		t.Parallel()
		tests := map[string]struct {
			config pkg.Config
			want   string
		}{
			"missing host": {
				config: pkg.Config{From: "noreply@example.com"},
				want:   `mail "default": host is required`,
			},
			"missing from": {
				config: pkg.Config{Host: "mail.example.com"},
				want:   `mail "default": from is required`,
			},
			"invalid from": {
				config: pkg.Config{Host: "mail.example.com", From: "Example <not an address>"},
				want:   "invalid from address",
			},
			"bare address": {
				config: pkg.Config{Host: "mail.example.com", From: "noreply@example.com"},
			},
			"display name": {
				config: pkg.Config{Host: "mail.example.com", From: "Example <noreply@example.com>"},
			},
		}

		for name, test := range tests {
			t.Run(name, func(t *testing.T) {
				err := test.config.Check("default")
				if test.want == "" {
					if err != nil {
						t.Fatalf("error = %v, want none", err)
					}
					return
				}
				if err == nil || !strings.Contains(err.Error(), test.want) {
					t.Fatalf("error = %v, want it to contain %q", err, test.want)
				}
			})
		}
	})

	t.Run("string elides the credential", func(t *testing.T) {
		t.Parallel()
		config := pkg.Config{
			Host:     "mail.example.com",
			Port:     587,
			Username: "noreply@example.com",
			Password: "hunter2",
			From:     "Example <noreply@example.com>",
		}

		got := config.String()
		for _, secret := range []string{"hunter2", "noreply@example.com:"} {
			if strings.Contains(got, secret) {
				t.Fatalf("String() = %q, want it to elide %q", got, secret)
			}
		}
		if !strings.Contains(got, "mail.example.com") || !strings.Contains(got, "587") {
			t.Fatalf("String() = %q, want it to name the host and port", got)
		}

		// The same holds through the verb an accidental log line would use.
		if formatted := fmt.Sprintf("%v", config); formatted != got {
			t.Fatalf("%%v = %q, want the redacted form %q", formatted, got)
		}
	})
}
