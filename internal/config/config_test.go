package config

import (
	"strings"
	"testing"
)

func TestLoad_BothPresent(t *testing.T) {
	t.Setenv("GITEA_URL", "https://gitea.example.com")
	t.Setenv("GITEA_TOKEN", "supersecret")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error when both vars present, got: %v", err)
	}
	if cfg.URL != "https://gitea.example.com" {
		t.Errorf("URL: got %q, want %q", cfg.URL, "https://gitea.example.com")
	}
	if cfg.Token != "supersecret" {
		t.Errorf("Token: got %q, want %q", cfg.Token, "supersecret")
	}
}

func TestLoad_MissingURL(t *testing.T) {
	t.Setenv("GITEA_URL", "")
	t.Setenv("GITEA_TOKEN", "supersecret")

	_, err := Load()
	if err == nil {
		t.Fatal("expected an error when GITEA_URL is empty, got nil")
	}
	if !strings.Contains(err.Error(), "GITEA_URL") {
		t.Errorf("error should name GITEA_URL, got: %v", err)
	}
}

func TestLoad_MissingToken(t *testing.T) {
	t.Setenv("GITEA_URL", "https://gitea.example.com")
	t.Setenv("GITEA_TOKEN", "")

	_, err := Load()
	if err == nil {
		t.Fatal("expected an error when GITEA_TOKEN is empty, got nil")
	}
	if !strings.Contains(err.Error(), "GITEA_TOKEN") {
		t.Errorf("error should name GITEA_TOKEN, got: %v", err)
	}
}

func TestConfig_String_RedactsToken(t *testing.T) {
	cfg := Config{URL: "https://gitea.example.com", Token: "supersecret"}
	got := cfg.String()

	if !strings.Contains(got, "https://gitea.example.com") {
		t.Errorf("String() should contain the URL, got: %q", got)
	}
	if strings.Contains(got, "supersecret") {
		t.Errorf("String() MUST NOT leak the token, got: %q", got)
	}
	if !strings.Contains(got, "redacted") {
		t.Errorf("String() should mark the token as redacted, got: %q", got)
	}
}
