package ps

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/smtp"
	"strings"

	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/runner"
)

// DefaultName is the server a script that names none resolves to. `new Mail` and
// mail() both resolve it.
const DefaultName = "default"

// DefaultMail is the provider used when a runtime's options name none. Such a
// provider holds no servers. mail() and `new Mail` refuse catchably, naming what is missing, as a
// CLI run that configures no mail block does.
var DefaultMail model.MailProvider = NewProvider(nil)

var _ model.MailProvider = (*MailProvider)(nil)

// Deliver passes one message to a transport, with the credential of the server
// it resolved to. A host swaps this function to send by something other than
// SMTP. It stays a function, not a second MailProvider: name resolution and
// tenant isolation run ahead; no host rewrites them there. A Deliver is host
// code and reads the host's settings.
type Deliver func(config Config, recipient, subject, body string) error

// errPlainTransport refuses a message a plain-text transport cannot send whole.
var errPlainTransport = errors.New("mail: this transport sends plain text only, so a message with an HTML part or a Reply-To cannot be delivered")

func (deliver Deliver) plain(config Config, message Message) error {
	if message.HTML != "" || message.ReplyTo != "" {
		return errPlainTransport
	}
	return deliver(config, message.Recipient, message.Subject, message.Body)
}

// MailProvider holds the credentials of a set of named mail servers.
//
// The constructor fills the map; no call changes it afterwards. No call
// registers or lists a server: a script names one and learns whether the
// delivery worked. That also lets the constructor check a name and reach the
// same verdict Send reaches.
type MailProvider struct {
	servers map[string]Config
	deliver func(Config, Message) error
}

// NewProvider returns a provider sending over SMTP to the named servers.
func NewProvider(servers map[string]Config) *MailProvider {
	return NewProviderFunc(nil, servers)
}

// NewProviderFunc is NewProvider with the transport replaced.
func NewProviderFunc(deliver Deliver, servers map[string]Config) *MailProvider {
	result := &MailProvider{
		servers: make(map[string]Config, len(servers)),
		deliver: deliverSMTP,
	}
	if deliver != nil {
		result.deliver = deliver.plain
	}
	for name, config := range servers {
		if config.Port == 0 {
			config.Port = DefaultPort
		}
		result.servers[strings.ToLower(name)] = config
	}
	return result
}

// Configured reports why name cannot accept a delivery, and nil when it can.
func (p *MailProvider) Configured(name string) error {
	_, err := p.resolve(name)
	return err
}

// Send sends one plain-text message via the named server.
func (p *MailProvider) Send(ctx context.Context, name, recipient, subject, body string) error {
	return p.SendMessage(ctx, Message{Server: name, Recipient: recipient, Subject: subject, Body: body})
}

// SendMessage sends message via the server it names.
func (p *MailProvider) SendMessage(_ context.Context, message Message) error {
	config, err := p.resolve(message.Server)
	if err != nil {
		return err
	}
	return p.deliver(config, message)
}

func (p *MailProvider) resolve(name string) (Config, error) {
	if name == "" {
		name = DefaultName
	}
	config, ok := p.servers[strings.ToLower(name)]
	if !ok {
		return Config{}, fmt.Errorf("no configuration found for mail server: %s", name)
	}
	return config, nil
}

func deliverSMTP(config Config, message Message) error {
	sender, err := envelopeAddress(config.From)
	if err != nil {
		return err
	}
	rendered, err := buildMessage(config.From, message)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	// A host that wants no authentication, mailhog being the usual one,
	// sets no username or password.
	var auth smtp.Auth
	if config.Username != "" && config.Password != "" {
		auth = smtp.PlainAuth("", config.Username, config.Password, config.Host)
	}

	if err := converse(config, auth, sender, message.Recipient, rendered); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}
	return nil
}

func converse(config Config, auth smtp.Auth, sender, recipient, message string) error {
	client, err := smtp.Dial(config.address())
	if err != nil {
		return err
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(config.tlsConfig()); err != nil {
			return err
		}
	}

	if auth != nil {
		if ok, _ := client.Extension("AUTH"); !ok {
			return errors.New("smtp: server doesn't support AUTH")
		}
		if err := client.Auth(auth); err != nil {
			return err
		}
	}

	if err := client.Mail(sender); err != nil {
		return err
	}
	if err := client.Rcpt(recipient); err != nil {
		return err
	}

	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := io.WriteString(writer, message); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}

	return client.Quit()
}

func provider(rt *runner.Runtime) model.MailProvider {
	if configured := rt.Mail(); configured != nil {
		return configured
	}
	return DefaultMail
}
