package ps_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
	mailstdlib "github.com/titpetric/phpscript/stdlib/ps"
)

func runMail(t *testing.T, provider *mailstdlib.Memory, source string) string {
	t.Helper()

	program, err := parser.Parse("<?php " + source + " ?>")
	if err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	options := runner.Options{}
	if provider != nil {
		options.Mail = provider
	}
	rt := testutil.Runtime(t, &output, options)
	stdlib.Register(rt)
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}
	return output.String()
}

func TestRegisterMail(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	mailstdlib.RegisterMail(rt)

	if _, ok := rt.LookupConstructor("Mail"); !ok {
		t.Error("new Mail resolves to nothing after Register")
	}
	if _, ok := rt.LookupFunc("mail"); !ok {
		t.Error("mail() resolves to nothing after Register")
	}
}

func TestMail_Send(t *testing.T) {
	t.Parallel()
	queue := mailstdlib.NewMemory("marketing")
	got := runMail(t, queue, `
		$mail = new Mail("marketing");
		$mail->send("list@example.com", "Newsletter", "Issue 1");
		$mail->send("list@example.com", "Newsletter", "Issue 2");
		echo "sent";
	`)
	if got != "sent" {
		t.Fatalf("output = %q, want %q", got, "sent")
	}

	messages := queue.Messages()
	if len(messages) != 2 {
		t.Fatalf("messages = %#v, want two", messages)
	}
	for i, want := range []string{"Issue 1", "Issue 2"} {
		if messages[i].Body != want || messages[i].Server != "marketing" {
			t.Errorf("message %d = %#v, want %q through marketing", i, messages[i], want)
		}
	}
}

func TestMail(t *testing.T) {
	t.Parallel()
	queue := mailstdlib.NewMemory()
	got := runMail(t, queue, `
		mail("recipient@example.com", "Subject", "Body");
		echo strtoupper("registered");
	`)
	if got != "REGISTERED" {
		t.Fatalf("output = %q, want %q", got, "REGISTERED")
	}

	want := mailstdlib.Message{
		Server:    "default",
		Recipient: "recipient@example.com",
		Subject:   "Subject",
		Body:      "Body",
	}
	if messages := queue.Messages(); len(messages) != 1 || messages[0] != want {
		t.Fatalf("messages = %#v, want %#v", messages, []mailstdlib.Message{want})
	}
}

func TestMailClass(t *testing.T) {
	t.Parallel()
	queue := mailstdlib.NewMemory("default", "marketing")
	got := runMail(t, queue, `
		$mail = new Mail;
		$mail->send("hello@example.com", "Contact request", "Body line");
		$campaigns = new Mail("marketing");
		$campaigns->send("list@example.com", "Newsletter", "Issue 1");
		echo "sent";
	`)
	if got != "sent" {
		t.Fatalf("output = %q, want %q", got, "sent")
	}

	want := []mailstdlib.Message{
		{Server: "default", Recipient: "hello@example.com", Subject: "Contact request", Body: "Body line"},
		{Server: "marketing", Recipient: "list@example.com", Subject: "Newsletter", Body: "Issue 1"},
	}
	messages := queue.Messages()
	if len(messages) != len(want) {
		t.Fatalf("messages = %#v, want %#v", messages, want)
	}
	for i := range want {
		if messages[i] != want[i] {
			t.Fatalf("message %d = %#v, want %#v", i, messages[i], want[i])
		}
	}
}

func TestMail_SendHTML(t *testing.T) {
	t.Parallel()
	queue := mailstdlib.NewMemory()
	got := runMail(t, queue, `
		$mail = new Mail;
		$mail->send("a@example.com", "Week sent back", "Open it to see why.", "<p>Open it to see why.</p>", "Team Lead <lead@example.com>");
		$mail->send("b@example.com", "Invitation", "Join us.", "", "lead@example.com");
		$mail->send("c@example.com", "Sign-in code", "", "<p>123456</p>");
		echo "sent";
	`)
	if got != "sent" {
		t.Fatalf("output = %q, want %q", got, "sent")
	}

	want := []mailstdlib.Message{
		{Server: "default", Recipient: "a@example.com", Subject: "Week sent back", Body: "Open it to see why.", HTML: "<p>Open it to see why.</p>", ReplyTo: `"Team Lead" <lead@example.com>`},
		{Server: "default", Recipient: "b@example.com", Subject: "Invitation", Body: "Join us.", ReplyTo: "lead@example.com"},
		{Server: "default", Recipient: "c@example.com", Subject: "Sign-in code", HTML: "<p>123456</p>"},
	}
	messages := queue.Messages()
	if len(messages) != len(want) {
		t.Fatalf("messages = %#v, want %#v", messages, want)
	}
	for i := range want {
		if messages[i] != want[i] {
			t.Errorf("message %d = %#v, want %#v", i, messages[i], want[i])
		}
	}
}

func TestMail_SendReplyToInjection(t *testing.T) {
	t.Parallel()
	for _, replyTo := range []string{
		`lead@example.com\r\nBcc: everyone@example.net`,
		`lead@example.com\nBcc: everyone@example.net`,
		`Lead <lead@example.com>\r\nBcc: everyone@example.net`,
		`lead@example.com, everyone@example.net`,
		`not an address`,
	} {
		t.Run(replyTo, func(t *testing.T) {
			t.Parallel()
			queue := mailstdlib.NewMemory()
			got := runMail(t, queue, `
				$mail = new Mail;
				try {
					$mail->send("a@example.com", "Subject", "Text", "<p>HTML</p>", "`+replyTo+`");
					echo "sent";
				} catch (Exception $e) {
					echo $e->getMessage();
				}
			`)
			if !strings.HasPrefix(got, "Mail::send(): argument #5 ($reply_to) must be one email address") {
				t.Fatalf("output = %q, want the refusal", got)
			}
			if messages := queue.Messages(); len(messages) != 0 {
				t.Fatalf("messages = %#v, want none", messages)
			}
		})
	}
}

type plainProvider struct{ model.MailProvider }

func TestMail_SendThroughAPlainProvider(t *testing.T) {
	t.Parallel()
	queue := mailstdlib.NewMemory()
	var output bytes.Buffer
	program, err := parser.Parse(`<?php
		$mail = new Mail;
		$mail->send("a@example.com", "Plain", "Text");
		foreach (array(array("<p>HTML</p>", ""), array("", "lead@example.com")) as $extra) {
			try {
				$mail->send("a@example.com", "Rich", "Text", $extra[0], $extra[1]);
				echo "sent\n";
			} catch (Exception $e) {
				echo $e->getMessage(), "\n";
			}
		}
	`)
	if err != nil {
		t.Fatal(err)
	}
	rt := testutil.Runtime(t, &output, runner.Options{Mail: plainProvider{queue}})
	stdlib.Register(rt)
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}

	refusal := "mail: this transport sends plain text only, so a message with an HTML part or a Reply-To cannot be delivered\n"
	if got := output.String(); got != refusal+refusal {
		t.Fatalf("output = %q, want the refusal twice", got)
	}
	want := mailstdlib.Message{Server: "default", Recipient: "a@example.com", Subject: "Plain", Body: "Text"}
	if messages := queue.Messages(); len(messages) != 1 || messages[0] != want {
		t.Fatalf("messages = %#v, want %#v", messages, []mailstdlib.Message{want})
	}
}

func TestMailUnknownServer(t *testing.T) {
	t.Parallel()
	queue := mailstdlib.NewMemory("default")
	got := runMail(t, queue, `
		try {
			$mail = new Mail("marketing");
			echo "constructed";
		} catch (Exception $e) {
			echo $e->getMessage();
		}
	`)
	if want := "no configuration found for mail server: marketing"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestMailTakesAName(t *testing.T) {
	t.Parallel()
	got := runMail(t, mailstdlib.NewMemory(), `
		try {
			$mail = new Mail(array("host" => "mail.example.com", "password" => "secret"));
			echo "constructed";
		} catch (Throwable $e) {
			echo $e->getMessage();
		}
	`)
	if !strings.Contains(got, "not the settings of one") {
		t.Fatalf("output = %q, want it to refuse the settings array", got)
	}
}

func TestMailUnconfigured(t *testing.T) {
	t.Parallel()
	got := runMail(t, nil, `
		echo function_exists("mail") ? "exists" : "missing";
		try {
			mail("a@example.com", "s", "b");
			echo "|sent";
		} catch (Exception $e) {
			echo "|" . $e->getMessage();
		}
	`)
	if want := "exists|no configuration found for mail server: default"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestMailExposesNoCredentialToScripts(t *testing.T) {
	t.Parallel()
	queue := mailstdlib.NewMemory("marketing")
	got := runMail(t, queue, `
		$mail = new Mail("marketing");
		echo json_encode($mail);
		echo "|" . count(get_object_vars($mail));
		echo "|" . ($mail->password === null ? "null" : "readable");
		echo "|" . ($mail->host === null ? "null" : "readable");
		echo "|" . ($mail->name === null ? "null" : "readable");
	`)
	if want := "{}|0|null|null|null"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
	if strings.Contains(got, "secret") {
		t.Fatalf("output = %q, want no credential in it", got)
	}
}

func TestMailBindingsAreContributed(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)

	if _, ok := rt.LookupConstructor("Mail"); !ok {
		t.Error("new Mail resolves to nothing on a runtime stdlib.Register set up")
	}
	if !rt.FunctionExists("mail") {
		t.Error("function_exists(\"mail\") is false on a runtime stdlib.Register set up")
	}
}
