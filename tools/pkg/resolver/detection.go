package resolver

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/tnierman/repository-config/tools/pkg/specfile"
)

func Evaluate(rule specfile.DetectionRule, repoPath string) (bool, error) {
	if len(rule.RequiresAll) > 0 {
		for _, sub := range rule.RequiresAll {
			ok, err := Evaluate(sub, repoPath)
			if err != nil {
				return false, err
			}
			if !ok {
				return false, nil
			}
		}
		return true, nil
	}

	if len(rule.RequiresAny) > 0 {
		for _, sub := range rule.RequiresAny {
			ok, err := Evaluate(sub, repoPath)
			if err != nil {
				return false, err
			}
			if ok {
				return true, nil
			}
		}
		return false, nil
	}

	if rule.FileExists != "" {
		path := filepath.Join(repoPath, rule.FileExists)
		_, err := os.Stat(path)
		if err == nil {
			return true, nil
		}
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("checking file %s: %w", path, err)
	}

	if rule.FileNotExists != "" {
		path := filepath.Join(repoPath, rule.FileNotExists)
		_, err := os.Stat(path)
		if os.IsNotExist(err) {
			return true, nil
		}
		if err == nil {
			return false, nil
		}
		return false, fmt.Errorf("checking file %s: %w", path, err)
	}

	if rule.FileContains != nil {
		path := filepath.Join(repoPath, rule.FileContains.Path)
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			return false, nil
		}
		if err != nil {
			return false, fmt.Errorf("reading file %s: %w", path, err)
		}
		re, err := regexp.Compile(rule.FileContains.Pattern)
		if err != nil {
			return false, fmt.Errorf("compiling pattern %q: %w", rule.FileContains.Pattern, err)
		}
		return re.Match(data), nil
	}

	if rule.GoModule != nil && *rule.GoModule {
		path := filepath.Join(repoPath, "go.mod")
		_, err := os.Stat(path)
		if err == nil {
			return true, nil
		}
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("checking go.mod: %w", err)
	}

	// Empty rule matches nothing
	return false, nil
}
