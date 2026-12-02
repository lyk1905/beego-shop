package config

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestConfigValidateProduction(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("StrongAdmin#Pass2026"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("generate bcrypt hash: %v", err)
	}

	validProd := Config{
		AppName:           "南巷市集",
		RunMode:           "prod",
		DataSource:        "directus",
		DirectusURL:       "https://cms.example.com",
		DirectusToken:     "prod-static-token",
		AdminUsername:     "opsadmin",
		AdminPasswordHash: string(hash),
		SessionSecret:     "0123456789abcdef0123456789abcdef",
	}
	if err := validProd.Validate(); err != nil {
		t.Fatalf("expected valid prod config to pass, got: %v", err)
	}

	// Missing everything in prod must fail fast with clear reasons.
	emptyProd := Config{RunMode: "prod", DataSource: "directus"}
	err = emptyProd.Validate()
	if err == nil {
		t.Fatalf("expected empty prod config to fail validation")
	}
	for _, want := range []string{"DIRECTUS_URL", "ADMIN_USERNAME", "SESSION_SECRET"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("expected validation error to mention %s, got: %v", want, err)
		}
	}

	// Memory store forbidden in prod.
	memProd := validProd
	memProd.DataSource = "memory"
	if err := memProd.Validate(); err == nil || !strings.Contains(err.Error(), "memory") {
		t.Fatalf("expected memory data source rejected in prod, got: %v", err)
	}

	// Weak plaintext password rejected.
	weakProd := validProd
	weakProd.AdminPasswordHash = ""
	weakProd.AdminPassword = "admin123"
	if err := weakProd.Validate(); err == nil {
		t.Fatalf("expected weak password rejected in prod")
	}

	// Short plaintext password (<12) rejected in prod.
	shortProd := validProd
	shortProd.AdminPasswordHash = ""
	shortProd.AdminPassword = "Short#123"
	if err := shortProd.Validate(); err == nil {
		t.Fatalf("expected short plaintext password rejected in prod")
	}

	// Invalid bcrypt hash rejected.
	badHash := validProd
	badHash.AdminPasswordHash = "not-a-bcrypt-hash"
	if err := badHash.Validate(); err == nil {
		t.Fatalf("expected invalid bcrypt hash rejected")
	}

	// Dev mode allows explicit memory store + non-weak explicit password without SESSION_SECRET.
	validDev := Config{
		RunMode:       "dev",
		DataSource:    "memory",
		AdminUsername: "devadmin",
		AdminPassword: "DevStrong#Password2026",
	}
	if err := validDev.Validate(); err != nil {
		t.Fatalf("expected valid dev config to pass, got: %v", err)
	}
}
