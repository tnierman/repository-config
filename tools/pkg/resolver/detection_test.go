package resolver

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tnierman/repository-config/tools/pkg/specfile"
)

func boolPtr(b bool) *bool { return &b }

func setupRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/test\n"), 0644)
	os.WriteFile(filepath.Join(dir, "Makefile"), []byte("include boilerplate/generated-includes.mk\nFIPS_ENABLED=true\n"), 0644)
	os.MkdirAll(filepath.Join(dir, "boilerplate"), 0755)
	os.WriteFile(filepath.Join(dir, "boilerplate", "update.cfg"), []byte("openshift/golang-osd-operator\n"), 0644)
	return dir
}

func TestEvaluate_FileExists(t *testing.T) {
	repo := setupRepo(t)

	rule := specfile.DetectionRule{FileExists: "go.mod"}
	ok, err := Evaluate(rule, repo)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error("expected go.mod to exist")
	}

	rule = specfile.DetectionRule{FileExists: "nonexistent.txt"}
	ok, err = Evaluate(rule, repo)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("expected nonexistent.txt to not exist")
	}
}

func TestEvaluate_FileNotExists(t *testing.T) {
	repo := setupRepo(t)

	rule := specfile.DetectionRule{FileNotExists: "nonexistent.txt"}
	ok, err := Evaluate(rule, repo)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error("expected true for nonexistent file")
	}

	rule = specfile.DetectionRule{FileNotExists: "go.mod"}
	ok, err = Evaluate(rule, repo)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("expected false for existing file")
	}
}

func TestEvaluate_FileContains(t *testing.T) {
	repo := setupRepo(t)

	rule := specfile.DetectionRule{
		FileContains: &specfile.FileContains{
			Path:    "Makefile",
			Pattern: `include boilerplate/generated-includes\.mk`,
		},
	}
	ok, err := Evaluate(rule, repo)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error("expected Makefile to contain boilerplate include")
	}

	rule = specfile.DetectionRule{
		FileContains: &specfile.FileContains{
			Path:    "Makefile",
			Pattern: `THIS_DOES_NOT_EXIST`,
		},
	}
	ok, err = Evaluate(rule, repo)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("expected false for non-matching pattern")
	}

	// Missing file
	rule = specfile.DetectionRule{
		FileContains: &specfile.FileContains{
			Path:    "nosuchfile",
			Pattern: `anything`,
		},
	}
	ok, err = Evaluate(rule, repo)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("expected false for missing file")
	}
}

func TestEvaluate_GoModule(t *testing.T) {
	repo := setupRepo(t)

	rule := specfile.DetectionRule{GoModule: boolPtr(true)}
	ok, err := Evaluate(rule, repo)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error("expected go module detected")
	}

	emptyDir := t.TempDir()
	ok, err = Evaluate(rule, emptyDir)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("expected no go module in empty dir")
	}
}

func TestEvaluate_RequiresAll(t *testing.T) {
	repo := setupRepo(t)

	rule := specfile.DetectionRule{
		RequiresAll: []specfile.DetectionRule{
			{FileExists: "go.mod"},
			{FileExists: "Makefile"},
		},
	}
	ok, err := Evaluate(rule, repo)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error("expected all to match")
	}

	rule = specfile.DetectionRule{
		RequiresAll: []specfile.DetectionRule{
			{FileExists: "go.mod"},
			{FileExists: "nonexistent"},
		},
	}
	ok, err = Evaluate(rule, repo)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("expected requires_all to fail when one rule fails")
	}
}

func TestEvaluate_RequiresAny(t *testing.T) {
	repo := setupRepo(t)

	rule := specfile.DetectionRule{
		RequiresAny: []specfile.DetectionRule{
			{FileExists: "nonexistent"},
			{FileExists: "go.mod"},
		},
	}
	ok, err := Evaluate(rule, repo)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error("expected any to match")
	}

	rule = specfile.DetectionRule{
		RequiresAny: []specfile.DetectionRule{
			{FileExists: "nope1"},
			{FileExists: "nope2"},
		},
	}
	ok, err = Evaluate(rule, repo)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("expected requires_any to fail when none match")
	}
}

func TestEvaluate_EmptyRule(t *testing.T) {
	repo := setupRepo(t)

	rule := specfile.DetectionRule{}
	ok, err := Evaluate(rule, repo)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("expected empty rule to not match")
	}
}
