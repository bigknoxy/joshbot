package cicfg

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestTrivyActionDisablesDatabaseCache guards the fix for #541: trivy-action
// restores its vulnerability database from the Actions cache and rewrites it
// daily with the stale contents it restored, so the database only advances
// when the cache entry is first created. Every trivy-action step must pass
// `cache: false` so the DB is fetched fresh. The guard scans every workflow
// file, so a trivy step added later fails CI instead of silently reintroducing
// a frozen scanner.
func TestTrivyActionDisablesDatabaseCache(t *testing.T) {
	workflowsDir := filepath.Join("..", "..", ".github", "workflows")
	entries, err := os.ReadDir(workflowsDir)
	if err != nil {
		t.Fatalf("read workflows dir: %v", err)
	}

	var problems []string
	steps := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".yml") && !strings.HasSuffix(name, ".yaml") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(workflowsDir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		var doc yaml.Node
		if err := yaml.Unmarshal(data, &doc); err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		steps += scanTrivySteps(&doc, name, &problems)
	}

	if steps == 0 {
		t.Fatal("found no aquasecurity/trivy-action steps; the guard would be vacuous")
	}
	if len(problems) > 0 {
		t.Fatalf("trivy database cache must be disabled:\n  - %s", strings.Join(problems, "\n  - "))
	}
}

// scanTrivySteps counts trivy-action steps and records any that do not set
// `with: cache: false`.
func scanTrivySteps(n *yaml.Node, file string, problems *[]string) int {
	if n == nil {
		return 0
	}
	if n.Kind == yaml.DocumentNode {
		if len(n.Content) == 0 {
			return 0
		}
		return scanTrivySteps(n.Content[0], file, problems)
	}
	if n.Kind != yaml.MappingNode {
		count := 0
		for _, child := range n.Content {
			count += scanTrivySteps(child, file, problems)
		}
		return count
	}

	count := 0
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, value := n.Content[i], n.Content[i+1]
		if key.Value == "uses" && value.Kind == yaml.ScalarNode &&
			strings.Contains(value.Value, "aquasecurity/trivy-action") {
			count++
			if !stepHasCacheDisabled(n) {
				*problems = append(*problems, fmt.Sprintf(
					"%s:%d: trivy-action step %q does not set `with: cache: false`",
					file, n.Line, stepName(n)))
			}
		}
	}
	for _, child := range n.Content {
		count += scanTrivySteps(child, file, problems)
	}
	return count
}

func stepHasCacheDisabled(step *yaml.Node) bool {
	for i := 0; i+1 < len(step.Content); i += 2 {
		if step.Content[i].Value != "with" || step.Content[i+1].Kind != yaml.MappingNode {
			continue
		}
		with := step.Content[i+1]
		for j := 0; j+1 < len(with.Content); j += 2 {
			if with.Content[j].Value != "cache" {
				continue
			}
			cache := with.Content[j+1]
			return (cache.Tag == "!!bool" && cache.Value == "false") ||
				(cache.Tag == "!!str" && cache.Value == "false")
		}
	}
	return false
}

func stepName(step *yaml.Node) string {
	for i := 0; i+1 < len(step.Content); i += 2 {
		if step.Content[i].Value == "name" && step.Content[i+1].Kind == yaml.ScalarNode {
			return step.Content[i+1].Value
		}
	}
	return "<unnamed>"
}
