package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	os.Setenv("PORT", "9999")
	os.Setenv("S3_BUCKET", "test-bucket")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if cfg.Port != "9999" {
		t.Errorf("Expected Port 9999, got %s", cfg.Port)
	}

	if cfg.S3Bucket != "test-bucket" {
		t.Errorf("Expected S3Bucket test-bucket, got %s", cfg.S3Bucket)
	}
}
