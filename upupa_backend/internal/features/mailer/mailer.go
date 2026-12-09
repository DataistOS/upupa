// upupa_backend/internal/features/mailer/mailer.go
package mailer

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
)

type Message struct {
	To      []string
	Subject string
	Body    string
	IsHTML  bool
}

type Sender interface {
	Send(ctx context.Context, msg Message) error
}

type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	UseTLS   bool
	Timeout  time.Duration
}

func LoadConfigFromEnv() Config {
	port := 587
	if rawPort := strings.TrimSpace(os.Getenv("SMTP_PORT")); rawPort != "" {
		if p, err := strconv.Atoi(rawPort); err == nil && p > 0 {
			port = p
		}
	}

	timeout := 10 * time.Second
	if rawTimeout := strings.TrimSpace(os.Getenv("SMTP_TIMEOUT_SECONDS")); rawTimeout != "" {
		if sec, err := strconv.Atoi(rawTimeout); err == nil && sec > 0 {
			timeout = time.Duration(sec) * time.Second
		}
	}

	useTLS := strings.EqualFold(strings.TrimSpace(os.Getenv("SMTP_TLS")), "true") || port == 465

	from := strings.TrimSpace(os.Getenv("SMTP_FROM"))
	if from == "" {
		from = "noreply@upupa.local"
	}

	return Config{
		Host:     strings.TrimSpace(os.Getenv("SMTP_HOST")),
		Port:     port,
		Username: strings.TrimSpace(os.Getenv("SMTP_USER")),
		Password: os.Getenv("SMTP_PASS"),
		From:     from,
		UseTLS:   useTLS,
		Timeout:  timeout,
	}
}

type Service struct {
	cfg Config
}

func NewService(cfg Config) *Service {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 10 * time.Second
	}
	if strings.TrimSpace(cfg.From) == "" {
		cfg.From = "noreply@upupa.local"
	}
	return &Service{cfg: cfg}
}

func NewFromEnv() *Service {
	return NewService(LoadConfigFromEnv())
}

func (s *Service) Configured() bool {
	return strings.TrimSpace(s.cfg.Host) != ""
}

func (s *Service) Send(ctx context.Context, msg Message) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	recipients := make([]string, 0, len(msg.To))
	for _, r := range msg.To {
		trimmed := strings.TrimSpace(r)
		if trimmed != "" {
			recipients = append(recipients, trimmed)
		}
	}
	if len(recipients) == 0 {
		return errors.New("mailer: at least one recipient is required")
	}

	if !s.Configured() {
		log.Printf("[mailer:noop] to=%s subject=%q (SMTP_HOST not set)", strings.Join(recipients, ","), msg.Subject)
		return nil
	}

	contentType := "text/plain; charset=UTF-8"
	if msg.IsHTML {
		contentType = "text/html; charset=UTF-8"
	}

	var raw bytes.Buffer
	raw.WriteString(fmt.Sprintf("From: %s\r\n", s.cfg.From))
	raw.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(recipients, ", ")))
	raw.WriteString(fmt.Sprintf("Subject: %s\r\n", msg.Subject))
	raw.WriteString("MIME-Version: 1.0\r\n")
	raw.WriteString(fmt.Sprintf("Content-Type: %s\r\n", contentType))
	raw.WriteString("\r\n")
	raw.WriteString(msg.Body)

	addr := netJoinHostPort(s.cfg.Host, s.cfg.Port)

	var auth smtp.Auth
	if s.cfg.Username != "" {
		auth = smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)
	}

	done := make(chan error, 1)
	go func() {
		if s.cfg.UseTLS && s.cfg.Port == 465 {
			done <- sendImplicitTLS(addr, s.cfg.Host, auth, s.cfg.From, recipients, raw.Bytes())
			return
		}
		done <- smtp.SendMail(addr, auth, s.cfg.From, recipients, raw.Bytes())
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}

func sendImplicitTLS(addr, host string, auth smtp.Auth, from string, to []string, msg []byte) error {
	tlsConfig := &tls.Config{
		ServerName: host,
		MinVersion: tls.VersionTLS12,
	}

	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("mailer: tls dial failed: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("mailer: smtp client failed: %w", err)
	}
	defer client.Close()

	if auth != nil {
		if ok, _ := client.Extension("AUTH"); ok {
			if err := client.Auth(auth); err != nil {
				return fmt.Errorf("mailer: smtp auth failed: %w", err)
			}
		}
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("mailer: mail from failed: %w", err)
	}
	for _, rcpt := range to {
		if err := client.Rcpt(rcpt); err != nil {
			return fmt.Errorf("mailer: rcpt to failed: %w", err)
		}
	}

	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("mailer: data command failed: %w", err)
	}
	if _, err := wc.Write(msg); err != nil {
		_ = wc.Close()
		return fmt.Errorf("mailer: write body failed: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("mailer: close data writer failed: %w", err)
	}

	return client.Quit()
}

func netJoinHostPort(host string, port int) string {
	return fmt.Sprintf("%s:%d", host, port)
}
