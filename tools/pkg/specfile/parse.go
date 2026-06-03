package specfile

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type FileContains struct {
	Path    string `yaml:"path"`
	Pattern string `yaml:"pattern"`
}

type DetectionRule struct {
	FileExists    string         `yaml:"file_exists,omitempty"`
	FileNotExists string         `yaml:"file_not_exists,omitempty"`
	FileContains  *FileContains  `yaml:"file_contains,omitempty"`
	GoModule      *bool          `yaml:"go_module,omitempty"`
	RequiresAll   []DetectionRule `yaml:"requires_all,omitempty"`
	RequiresAny   []DetectionRule `yaml:"requires_any,omitempty"`
}

type Spec struct {
	Name        string        `yaml:"name"`
	Description string        `yaml:"description"`
	Governs     []string      `yaml:"governs"`
	Detection   DetectionRule `yaml:"detection"`
	Tier        string        `yaml:"tier"`

	// FilePath is the path to the spec file relative to the specs directory.
	FilePath string `yaml:"-"`
	// Body is the markdown content after the frontmatter.
	Body string `yaml:"-"`
}

func Parse(path string) (*Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading spec file %s: %w", path, err)
	}

	frontmatter, body, err := splitFrontmatter(string(data))
	if err != nil {
		return nil, fmt.Errorf("parsing frontmatter in %s: %w", path, err)
	}

	var spec Spec
	if err := yaml.Unmarshal([]byte(frontmatter), &spec); err != nil {
		return nil, fmt.Errorf("unmarshaling frontmatter in %s: %w", path, err)
	}

	spec.Body = body
	return &spec, nil
}

func ParseAll(specsDir string) ([]*Spec, error) {
	var specs []*Spec

	err := filepath.WalkDir(specsDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}

		spec, err := Parse(path)
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(specsDir, path)
		if err != nil {
			return fmt.Errorf("computing relative path for %s: %w", path, err)
		}
		spec.FilePath = rel

		specs = append(specs, spec)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walking specs directory %s: %w", specsDir, err)
	}

	return specs, nil
}

func splitFrontmatter(content string) (string, string, error) {
	scanner := bufio.NewScanner(strings.NewReader(content))

	if !scanner.Scan() || strings.TrimSpace(scanner.Text()) != "---" {
		return "", "", fmt.Errorf("file does not start with --- frontmatter delimiter")
	}

	var frontmatterLines []string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "---" {
			frontmatter := strings.Join(frontmatterLines, "\n")
			// Everything after the closing --- is the body
			var bodyLines []string
			for scanner.Scan() {
				bodyLines = append(bodyLines, scanner.Text())
			}
			body := strings.Join(bodyLines, "\n")
			return frontmatter, strings.TrimSpace(body), nil
		}
		frontmatterLines = append(frontmatterLines, line)
	}

	return "", "", fmt.Errorf("no closing --- frontmatter delimiter found")
}
