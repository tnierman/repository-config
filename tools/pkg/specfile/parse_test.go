package specfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParse(t *testing.T) {
	content := `---
name: test-spec
description: A test spec
governs:
  - Makefile
  - build/Dockerfile
detection:
  requires_all:
    - file_exists: go.mod
    - file_contains:
        path: Makefile
        pattern: "include boilerplate"
tier: structure
---

# Test Spec

## Requirements

Some requirements here.
`

	dir := t.TempDir()
	path := filepath.Join(dir, "test.md")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	spec, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}

	if spec.Name != "test-spec" {
		t.Errorf("name = %q, want %q", spec.Name, "test-spec")
	}
	if spec.Description != "A test spec" {
		t.Errorf("description = %q, want %q", spec.Description, "A test spec")
	}
	if len(spec.Governs) != 2 {
		t.Fatalf("governs len = %d, want 2", len(spec.Governs))
	}
	if spec.Governs[0] != "Makefile" || spec.Governs[1] != "build/Dockerfile" {
		t.Errorf("governs = %v, want [Makefile build/Dockerfile]", spec.Governs)
	}
	if spec.Tier != "structure" {
		t.Errorf("tier = %q, want %q", spec.Tier, "structure")
	}
	if len(spec.Detection.RequiresAll) != 2 {
		t.Fatalf("detection.requires_all len = %d, want 2", len(spec.Detection.RequiresAll))
	}
	if spec.Detection.RequiresAll[0].FileExists != "go.mod" {
		t.Errorf("detection.requires_all[0].file_exists = %q, want %q", spec.Detection.RequiresAll[0].FileExists, "go.mod")
	}
	if spec.Detection.RequiresAll[1].FileContains == nil {
		t.Fatal("detection.requires_all[1].file_contains is nil")
	}
	if spec.Detection.RequiresAll[1].FileContains.Path != "Makefile" {
		t.Errorf("file_contains.path = %q, want %q", spec.Detection.RequiresAll[1].FileContains.Path, "Makefile")
	}
	if spec.Body == "" {
		t.Error("body is empty")
	}
	if spec.Body != "# Test Spec\n\n## Requirements\n\nSome requirements here." {
		t.Errorf("body = %q", spec.Body)
	}
}

func TestParseAll(t *testing.T) {
	dir := t.TempDir()

	sub := filepath.Join(dir, "build")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}

	spec1 := `---
name: spec-one
description: First
governs:
  - Makefile
detection:
  file_exists: Makefile
tier: presence
---

Body one.
`
	spec2 := `---
name: spec-two
description: Second
governs:
  - Dockerfile
detection:
  file_exists: Dockerfile
tier: presence
---

Body two.
`

	if err := os.WriteFile(filepath.Join(dir, "one.md"), []byte(spec1), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "two.md"), []byte(spec2), 0644); err != nil {
		t.Fatal(err)
	}
	// Non-md file should be ignored
	if err := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("not a spec"), 0644); err != nil {
		t.Fatal(err)
	}

	specs, err := ParseAll(dir)
	if err != nil {
		t.Fatal(err)
	}

	if len(specs) != 2 {
		t.Fatalf("got %d specs, want 2", len(specs))
	}

	byName := make(map[string]*Spec)
	for _, s := range specs {
		byName[s.Name] = s
	}

	if s, ok := byName["spec-one"]; !ok {
		t.Error("missing spec-one")
	} else if s.FilePath != "one.md" {
		t.Errorf("spec-one filepath = %q, want %q", s.FilePath, "one.md")
	}

	if s, ok := byName["spec-two"]; !ok {
		t.Error("missing spec-two")
	} else if s.FilePath != filepath.Join("build", "two.md") {
		t.Errorf("spec-two filepath = %q, want %q", s.FilePath, filepath.Join("build", "two.md"))
	}
}

func TestSplitFrontmatter_NoOpening(t *testing.T) {
	_, _, err := splitFrontmatter("no frontmatter here")
	if err == nil {
		t.Error("expected error for missing opening delimiter")
	}
}

func TestSplitFrontmatter_NoClosing(t *testing.T) {
	_, _, err := splitFrontmatter("---\nname: test\n")
	if err == nil {
		t.Error("expected error for missing closing delimiter")
	}
}
