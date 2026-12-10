// upupa_backend/cmd/static/serve_test.go
package main

import (
	"errors"
	"net/http"
	"testing"
)

func TestNewServeCommand_VersionFlag(t *testing.T) {
	origHook := preServeHook
	defer func() { preServeHook = origHook }()

	hookCalled := false
	preServeHook = func() error {
		hookCalled = true
		return nil
	}

	cmd := NewServeCommand(http.NewServeMux(), "v1.2.3")
	cmd.SetArgs([]string{"--version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected nil error for --version flag, got %v", err)
	}
	if hookCalled {
		t.Fatal("expected preServeHook not to run when --version is set")
	}
}

func TestNewServeCommand_PreServeHookError(t *testing.T) {
	origHook := preServeHook
	defer func() { preServeHook = origHook }()

	expectedErr := errors.New("pre-serve migration failed")
	preServeHook = func() error {
		return expectedErr
	}

	cmd := NewServeCommand(http.NewServeMux(), "v1.0.0")
	cmd.SetArgs([]string{})

	err := cmd.Execute()
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}
}

func TestNewServeCommand_InvalidListenAddr(t *testing.T) {
	origHook := preServeHook
	defer func() { preServeHook = origHook }()

	preServeHook = func() error { return nil }

	cmd := NewServeCommand(http.NewServeMux(), "v1.0.0")
	cmd.SetArgs([]string{"--http", "invalid-address"})

	if err := cmd.Execute(); err == nil {
		t.Fatal("expected error for invalid --http address")
	}
}
