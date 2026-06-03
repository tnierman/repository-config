package override

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_NoFile(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Version != 1 {
		t.Errorf("version = %d, want 1", cfg.Version)
	}
	if len(cfg.Overrides) != 0 {
		t.Errorf("overrides len = %d, want 0", len(cfg.Overrides))
	}
}

func TestLoad_ValidFile(t *testing.T) {
	dir := t.TempDir()
	content := `version: 1
overrides:
  - spec: dependabot
    files:
      - .github/dependabot.yml
    reason: "Custom config"
    approved-by: tnierman
    approved-date: "2026-05-15"
  - spec: golangci
    files:
      - .golangci.yml
      - .golangci.yaml
    reason: "Special lint rules"
    approved-by: clcollins
    approved-date: "2026-04-01"
`
	if err := os.WriteFile(filepath.Join(dir, ".repository-config.yaml"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	if len(cfg.Overrides) != 2 {
		t.Fatalf("overrides len = %d, want 2", len(cfg.Overrides))
	}

	specs := cfg.OverriddenSpecs()
	if _, ok := specs["dependabot"]; !ok {
		t.Error("missing dependabot override")
	}
	if _, ok := specs["golangci"]; !ok {
		t.Error("missing golangci override")
	}

	files := cfg.OverriddenFiles()
	if _, ok := files[".github/dependabot.yml"]; !ok {
		t.Error("missing .github/dependabot.yml in overridden files")
	}
	if _, ok := files[".golangci.yml"]; !ok {
		t.Error("missing .golangci.yml in overridden files")
	}
	if _, ok := files[".golangci.yaml"]; !ok {
		t.Error("missing .golangci.yaml in overridden files")
	}
}

func TestLoad_BadVersion(t *testing.T) {
	dir := t.TempDir()
	content := `version: 99
overrides: []
`
	if err := os.WriteFile(filepath.Join(dir, ".repository-config.yaml"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(dir)
	if err == nil {
		t.Error("expected error for unsupported version")
	}
}
