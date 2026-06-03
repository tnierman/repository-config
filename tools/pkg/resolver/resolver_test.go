package resolver

import (
	"os"
	"path/filepath"
	"testing"
)

func writeSpec(t *testing.T, dir, relPath, content string) {
	t.Helper()
	full := filepath.Join(dir, relPath)
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestResolve_BasicMatching(t *testing.T) {
	specsDir := t.TempDir()
	repoDir := t.TempDir()

	// Create a Go repo with a Makefile
	os.WriteFile(filepath.Join(repoDir, "go.mod"), []byte("module test\n"), 0644)
	os.WriteFile(filepath.Join(repoDir, "Makefile"), []byte("all: build\n"), 0644)

	// Spec that matches: go.mod exists
	writeSpec(t, specsDir, "build/gomod.md", `---
name: gomod
description: Go module check
governs:
  - go.mod
detection:
  file_exists: go.mod
tier: presence
---
Body.
`)

	// Spec that doesn't match: boilerplate dir
	writeSpec(t, specsDir, "build/boilerplate.md", `---
name: boilerplate
description: Boilerplate check
governs:
  - boilerplate/update.cfg
detection:
  file_exists: boilerplate/update.cfg
tier: structure
---
Body.
`)

	result, err := Resolve(specsDir, repoDir)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Active) != 1 {
		t.Fatalf("active len = %d, want 1", len(result.Active))
	}
	if result.Active[0] != filepath.Join("build", "gomod.md") {
		t.Errorf("active[0] = %q, want %q", result.Active[0], filepath.Join("build", "gomod.md"))
	}
	// No cache means all matched are proposed additions
	if len(result.ProposedAdditions) != 1 {
		t.Errorf("proposed_additions len = %d, want 1", len(result.ProposedAdditions))
	}
}

func TestResolve_WithOverrides(t *testing.T) {
	specsDir := t.TempDir()
	repoDir := t.TempDir()

	os.WriteFile(filepath.Join(repoDir, "go.mod"), []byte("module test\n"), 0644)
	os.WriteFile(filepath.Join(repoDir, "Makefile"), []byte("all: build\n"), 0644)

	// Override file that excludes the gomod spec
	overrideContent := `version: 1
overrides:
  - spec: gomod
    files:
      - go.mod
    reason: "Custom go.mod"
    approved-by: test
    approved-date: "2026-01-01"
`
	os.WriteFile(filepath.Join(repoDir, ".repository-config.yaml"), []byte(overrideContent), 0644)

	writeSpec(t, specsDir, "gomod.md", `---
name: gomod
description: Go module check
governs:
  - go.mod
detection:
  file_exists: go.mod
tier: presence
---
Body.
`)

	writeSpec(t, specsDir, "makefile.md", `---
name: makefile
description: Makefile check
governs:
  - Makefile
detection:
  file_exists: Makefile
tier: presence
---
Body.
`)

	result, err := Resolve(specsDir, repoDir)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Active) != 1 {
		t.Fatalf("active len = %d, want 1", len(result.Active))
	}
	if result.Active[0] != "makefile.md" {
		t.Errorf("active[0] = %q, want %q", result.Active[0], "makefile.md")
	}
	if len(result.Overridden) != 1 {
		t.Fatalf("overridden len = %d, want 1", len(result.Overridden))
	}
	if result.Overridden[0].Spec != "gomod" {
		t.Errorf("overridden[0].spec = %q, want %q", result.Overridden[0].Spec, "gomod")
	}
}

func TestResolve_CacheDiffDetection(t *testing.T) {
	specsDir := t.TempDir()
	repoDir := t.TempDir()

	os.WriteFile(filepath.Join(repoDir, "go.mod"), []byte("module test\n"), 0644)
	os.WriteFile(filepath.Join(repoDir, "Makefile"), []byte("all: build\n"), 0644)

	// Write a cached manifest that includes an old spec and is missing a new one
	cacheDir := filepath.Join(repoDir, ".repository-config")
	os.MkdirAll(cacheDir, 0755)
	cacheContent := `resolved-at: "2026-01-01T00:00:00Z"
reference-ref: old123
specs:
  - old-spec.md
`
	os.WriteFile(filepath.Join(cacheDir, "resolved-specs.yaml"), []byte(cacheContent), 0644)

	writeSpec(t, specsDir, "gomod.md", `---
name: gomod
description: Go module check
governs:
  - go.mod
detection:
  file_exists: go.mod
tier: presence
---
Body.
`)

	result, err := Resolve(specsDir, repoDir)
	if err != nil {
		t.Fatal(err)
	}

	// Active should be the cached set
	if len(result.Active) != 1 || result.Active[0] != "old-spec.md" {
		t.Errorf("active = %v, want [old-spec.md]", result.Active)
	}
	if len(result.ProposedAdditions) != 1 || result.ProposedAdditions[0] != "gomod.md" {
		t.Errorf("proposed_additions = %v, want [gomod.md]", result.ProposedAdditions)
	}
	if len(result.ProposedRemovals) != 1 || result.ProposedRemovals[0] != "old-spec.md" {
		t.Errorf("proposed_removals = %v, want [old-spec.md]", result.ProposedRemovals)
	}
}
