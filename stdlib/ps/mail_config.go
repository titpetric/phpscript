package ps

import (
	"crypto/tls"
	"fmt"
	netmail "net/mail"
	"strings"
)

// DefaultPort is the plain SMTP port. A provider fills it in for a server that
// names none. Submission hosts listen on 587.
const DefaultPort = 25

// Config contains the connection and sender settings for one mail server.
//
// Config is host configuration; it does not reach a script: a provider holds
// it, reads it inside a delivery, and returns the outcome alone. Config is no
// binding return type anywhere, which keeps a password out of the runtime
// scope.
type Config struct {
	Host     string `yaml:"host" json:"host"`
	Port     int    `yaml:"port" json:"port"`
	Username string `yaml:"username" json:"username"`
	Password string `yaml:"password" json:"password"`
	From     string `yaml:"from" json:"from"`

	// Insecure accepts the STARTTLS certificate without verifying its chain or
	// names. Hosts presenting a self-signed certificate, or one lacking
	// subjectAltName, are unreachable otherwise.
	Insecure bool `yaml:"insecure" json:"insecure"`
}

// String renders the settings that identify a server.
func (c Config) String() string {
	auth := "no"
	if c.Username != "" || c.Password != "" {
		auth = "yes"
	}
	return fmt.Sprintf("smtp://%s:%d from=%q auth=%s insecure=%t", c.Host, c.Port, c.From, auth, c.Insecure)
}

// Check reports whether the server is usable, naming it.
func (c Config) Check(name string) error {
	if c.Host == "" {
		return fmt.Errorf("mail %q: host is required", name)
	}
	if c.From == "" {
		return fmt.Errorf("mail %q: from is required", name)
	}
	if _, err := envelopeAddress(c.From); err != nil {
		return fmt.Errorf("mail %q: %w", name, err)
	}
	return nil
}

func (c Config) address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func (c Config) tlsConfig() *tls.Config {
	return &tls.Config{
		ServerName:         c.Host,
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: c.Insecure, //nolint:gosec // opt-in, see Config.Insecure
	}
}

func envelopeAddress(from string) (string, error) {
	if !strings.ContainsAny(from, "<>") {
		return from, nil
	}
	address, err := netmail.ParseAddress(from)
	if err != nil {
		return "", fmt.Errorf("invalid from address %q: %w", from, err)
	}
	return address.Address, nil
}
