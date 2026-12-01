package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The image CI builds must be the image a fresh build produces.
//
// The runtime stage installs its packages by name, and BuildKit keys that
// layer on the command rather than on what the alpine repository holds
// today: serving it from the build cache is how the published v1.73.0 image
// ended up with libssl3 3.5.9-r1 and CVE-2026-124709, while a build by
// hand fetched 3.5.10-r0 and scanned clean (#539). The scan was right and
// the image was wrong, and nothing in the tree could say so.
//
// So every workflow that builds the image says `no-cache-filters: runtime`,
// which takes the runtime stage out of the cache lookup. The builder stage
// stays cached: it is content-addressed and it is the expensive part.
func TestImageBuildsRebuildTheRuntimeStage(t *testing.T) {
	dockerfile := readRepoFile(t, "Dockerfile")
	if !strings.Contains(dockerfile, "AS runtime") {
		t.Fatal("the Dockerfile no longer has a stage named runtime; " +
			"update the workflows' no-cache-filters and this test to match")
	}

	for _, name := range workflowFiles(t) {
		workflow := readRepoFile(t, ".github/workflows/"+name)
		steps := buildPushSteps(workflow)
		if len(steps) == 0 {
			continue
		}
		for _, step := range steps {
			if !stepRebuildsTheRuntimeStage(step) {
				t.Errorf("%s builds the image in a step that serves the runtime "+
					"stage from the build cache. The image then carries the alpine "+
					"packages as of the day the layer was first built, not as of "+
					"today -- that is how CVE-2026-124709 reached the published "+
					"v1.73.0 image (#539). Add `no-cache-filters: runtime` to the "+
					"step.", name)
			}
		}
	}
}

// The runtime stage must upgrade the packages the base image ships.
//
// The base image is pinned by digest, so it carries the packages it was built
// with. `apk add` leaves an already-installed package alone, so a package the
// base ships stays at the base's version however fresh the build is -- until
// it is named explicitly, which is how zlib, libssl3 and libcrypto3 each
// outlived a base bump (#495) and how busybox outlived one more
// (CVE-2026-140044, #539). Naming every package one CVE at a time leaves the
// list one CVE behind, so the runtime stage upgrades them all.
func TestTheRuntimeStageUpgradesThePackagesTheBaseImageShips(t *testing.T) {
	dockerfile := readRepoFile(t, "Dockerfile")

	runtime := runtimeStage(dockerfile)
	if runtime == "" {
		t.Fatal("the Dockerfile no longer has a stage named runtime; " +
			"update the workflows' no-cache-filters and this test to match")
	}

	if !runsApkUpgrade(runtime) {
		t.Errorf("the runtime stage does not upgrade the packages the base image " +
			"ships. A package the base image carries stays at the base's version " +
			"however fresh the build is, and the scan is what notices -- but only " +
			"after the package has been published with a fix (#495, #539). Upgrade " +
			"them all with `apk upgrade`.")
	}
}

// runsApkUpgrade reports whether a Dockerfile stage runs `apk upgrade`.
//
// The command is looked for in the stage's commands, not in its comments: the
// comment above the step says what `apk upgrade` is for, and a comment is not
// what upgrades a package.
func runsApkUpgrade(stage string) bool {
	for _, line := range strings.Split(stage, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "apk upgrade") {
			return true
		}
	}
	return false
}

// runtimeStage returns the part of a Dockerfile that follows the stage named
// runtime.
func runtimeStage(dockerfile string) string {
	const marker = "AS runtime"
	idx := strings.Index(dockerfile, marker)
	if idx < 0 {
		return ""
	}
	return dockerfile[idx:]
}

// workflowFiles lists every workflow in the repository, so a workflow added
// later is covered by the same rule rather than by the next person's memory.
func workflowFiles(t *testing.T) []string {
	t.Helper()

	entries, err := os.ReadDir(filepath.Join(repoRoot(t), ".github", "workflows"))
	if err != nil {
		t.Fatalf("read .github/workflows: %v", err)
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || (!strings.HasSuffix(name, ".yml") && !strings.HasSuffix(name, ".yaml")) {
			continue
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		t.Fatal("no workflow files found; this test would check nothing")
	}
	return names
}

// stepRebuildsTheRuntimeStage reports whether a build step asks buildx to
// leave the runtime stage out of the cache.
func stepRebuildsTheRuntimeStage(step string) bool {
	for _, line := range strings.Split(step, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "no-cache-filters:") {
			continue
		}
		for _, filter := range strings.Split(strings.TrimPrefix(trimmed, "no-cache-filters:"), ",") {
			if strings.TrimSpace(filter) == "runtime" {
				return true
			}
		}
	}
	return false
}

// buildPushSteps returns the steps of a workflow that build an image with
// docker/build-push-action.
//
// The workflow file is scanned line by line rather than parsed: the repository
// takes no YAML dependency, and a step is a block of lines that starts at a
// list item and ends at the next one.
func buildPushSteps(workflow string) []string {
	lines := strings.Split(workflow, "\n")

	var steps []string
	for i, line := range lines {
		if !strings.Contains(line, "uses: docker/build-push-action") {
			continue
		}

		start := i
		for start > 0 && !isWorkflowListItem(lines[start]) {
			start--
		}
		end := i + 1
		for end < len(lines) && !isWorkflowListItem(lines[end]) {
			end++
		}
		steps = append(steps, strings.Join(lines[start:end], "\n"))
	}
	return steps
}

// isWorkflowListItem reports whether a line starts a new list item at the
// indentation the workflow files use for steps.
func isWorkflowListItem(line string) bool {
	return strings.HasPrefix(line, "      - ") || strings.HasPrefix(line, "    - ")
}
