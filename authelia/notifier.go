package authelia

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// ErrConfigUnreadable reports that configuration.yml isn't plain YAML, so
// this application can't change it.
var ErrConfigUnreadable = errors.New("authelia: configuration.yml can't be edited here because it isn't plain YAML")

// Mailer is a mail server, as a form describes it.
type Mailer struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	// Security is starttls, tls (TLS from the first byte), or none.
	Security string `json:"security"`
	Username string `json:"username"`
	Password string `json:"-"`
	// Sender is the address email comes from, and SenderName the name shown.
	Sender     string `json:"sender"`
	SenderName string `json:"sender_name"`
}

// Mailer returns the mail server configuration.yml names, or nil when
// Authelia writes its email to a file.
func (i Inspection) Mailer() *Mailer {
	if i.SMTP == nil {
		return nil
	}

	mailer := &Mailer{Username: i.SMTP.Username, Password: i.SMTP.Password, Security: "starttls"}

	if address, err := url.Parse(i.SMTP.Address); err == nil {
		mailer.Host = address.Hostname()
		fmt.Sscan(address.Port(), &mailer.Port)

		switch address.Scheme {
		case "submissions", "smtps":
			mailer.Security = "tls"
		}
		if mailer.Port == 0 {
			mailer.Port = map[string]int{"smtp": 25, "submission": 587, "submissions": 465, "smtps": 465}[address.Scheme]
		}
	}
	if i.SMTP.DisableRequireTLS {
		mailer.Security = "none"
	}

	if sender, err := mail.ParseAddress(i.SMTP.Sender); err == nil {
		mailer.Sender, mailer.SenderName = sender.Address, sender.Name
	}

	return mailer
}

func (m Mailer) address() string {
	scheme := "smtp"
	if m.Security == "tls" {
		scheme = "submissions"
	}

	return scheme + "://" + net.JoinHostPort(m.Host, fmt.Sprint(m.Port))
}

func (m Mailer) from() string {
	return (&mail.Address{Name: m.SenderName, Address: m.Sender}).String()
}

// SetMailer makes Authelia send its email through mailer, or write it to its
// notification file when mailer is nil. It returns the configuration it
// replaced, for [Store.RestoreConfig].
func (s *Store) SetMailer(mailer *Mailer) (previous []byte, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	previous, err = s.read(configFile)
	if err != nil {
		return nil, err
	}

	var document yaml.Node
	if err := yaml.Unmarshal(previous, &document); err != nil || document.Kind == 0 || document.Content[0].Kind != yaml.MappingNode {
		return nil, ErrConfigUnreadable
	}

	notifier := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	if mailer == nil {
		filesystem := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		setMappingValue(filesystem, "filename", stringNode(s.internalPath("notification.txt")))
		setMappingValue(notifier, "filesystem", filesystem)
	} else {
		server := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		setMappingValue(server, "address", stringNode(mailer.address()))
		if mailer.Username != "" {
			setMappingValue(server, "username", stringNode(mailer.Username))
			setMappingValue(server, "password", stringNode(mailer.Password))
		}
		setMappingValue(server, "sender", stringNode(mailer.from()))
		if mailer.Security == "none" {
			setMappingValue(server, "disable_require_tls", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"})
		}
		setMappingValue(notifier, "smtp", server)
	}
	setMappingValue(document.Content[0], "notifier", notifier)

	updated, err := yaml.Marshal(&document)
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", configFile, err)
	}

	return previous, s.write(configFile, updated)
}

// RestoreConfig puts back a configuration.yml that an edit replaced.
func (s *Store) RestoreConfig(previous []byte) error {
	return s.write(configFile, previous)
}

// Send sends one email through the mail server, the way Authelia would.
func (m Mailer) Send(ctx context.Context, to, subject, body string) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	address := net.JoinHostPort(m.Host, fmt.Sprint(m.Port))
	dialer := &net.Dialer{}

	var connection net.Conn
	var err error
	if m.Security == "tls" {
		connection, err = (&tls.Dialer{NetDialer: dialer, Config: &tls.Config{ServerName: m.Host}}).DialContext(ctx, "tcp", address)
	} else {
		connection, err = dialer.DialContext(ctx, "tcp", address)
	}
	if err != nil {
		return fmt.Errorf("connect to %s: %w", address, err)
	}
	defer connection.Close()

	if deadline, ok := ctx.Deadline(); ok {
		connection.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(connection, m.Host)
	if err != nil {
		return fmt.Errorf("greet %s: %w", address, err)
	}
	defer client.Close()

	encrypted := m.Security == "tls"
	if m.Security == "starttls" {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return fmt.Errorf("%s doesn't offer STARTTLS: choose TLS or no encryption", address)
		}
		if err := client.StartTLS(&tls.Config{ServerName: m.Host}); err != nil {
			return fmt.Errorf("start TLS with %s: %w", address, err)
		}
		encrypted = true
	}

	if m.Username != "" {
		if err := client.Auth(plainAuth{username: m.Username, password: m.Password, encrypted: encrypted}); err != nil {
			return fmt.Errorf("sign in to %s: %w", address, err)
		}
	}

	if err := client.Mail(m.Sender); err != nil {
		return fmt.Errorf("send from %s: %w", m.Sender, err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("send to %s: %w", to, err)
	}

	message, err := client.Data()
	if err != nil {
		return err
	}

	headers := "From: " + m.from() + "\r\nTo: " + to + "\r\nSubject: " + subject + "\r\nDate: " + time.Now().Format(time.RFC1123Z) + "\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n"
	if _, err := message.Write([]byte(headers + strings.ReplaceAll(body, "\n", "\r\n") + "\r\n")); err != nil {
		return err
	}
	if err := message.Close(); err != nil {
		return fmt.Errorf("send the message: %w", err)
	}

	return client.Quit()
}

// plainAuth signs in with a password. Unlike net/smtp's own, it also does so
// over a connection without TLS, which the form calls out as unencrypted.
type plainAuth struct {
	username, password string
	encrypted          bool
}

func (a plainAuth) Start(*smtp.ServerInfo) (string, []byte, error) {
	return "PLAIN", []byte("\x00" + a.username + "\x00" + a.password), nil
}

func (a plainAuth) Next(_ []byte, more bool) ([]byte, error) {
	if more {
		return nil, errors.New("the mail server asked for more than a password")
	}

	return nil, nil
}
