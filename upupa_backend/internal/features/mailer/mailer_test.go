// upupa_backend/internal/features/mailer/mailer_test.go
package mailer

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestLoadConfigFromEnvAndNewService(t *testing.T) {
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_PORT", "465")
	t.Setenv("SMTP_USER", "user@example.com")
	t.Setenv("SMTP_PASS", "secret")
	t.Setenv("SMTP_FROM", "alerts@example.com")
	t.Setenv("SMTP_TIMEOUT_SECONDS", "5")

	cfg := LoadConfigFromEnv()
	if cfg.Host != "smtp.example.com" || cfg.Port != 465 || !cfg.UseTLS {
		t.Fatalf("unexpected SMTP config: %+v", cfg)
	}
	if cfg.Timeout != 5*time.Second {
		t.Fatalf("expected timeout 5s, got %v", cfg.Timeout)
	}

	svc := NewService(cfg)
	if !svc.Configured() {
		t.Fatal("expected service to report Configured() == true")
	}

	unconfigured := NewService(Config{})
	if unconfigured.Configured() {
		t.Fatal("expected empty config service to report Configured() == false")
	}
	if unconfigured.cfg.From != "noreply@upupa.local" {
		t.Fatalf("expected default From address, got %q", unconfigured.cfg.From)
	}
}

func TestMailerService_SendValidationNoopAndContextCancel(t *testing.T) {
	svc := NewFromEnv()
	t.Setenv("SMTP_HOST", "")
	svc = NewFromEnv()

	if err := svc.Send(context.Background(), Message{Subject: "Hi", Body: "Test"}); err == nil {
		t.Fatal("expected error when no recipients are provided")
	}

	err := svc.Send(context.Background(), Message{
		To:      []string{"  dev@example.com  "},
		Subject: "Hello",
		Body:    "<b>Hi</b>",
		IsHTML:  true,
	})
	if err != nil {
		t.Fatalf("expected noop send to succeed without SMTP_HOST, got: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := svc.Send(ctx, Message{To: []string{"dev@example.com"}, Subject: "Cancel"}); err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("expected context canceled error, got: %v", err)
	}
}
