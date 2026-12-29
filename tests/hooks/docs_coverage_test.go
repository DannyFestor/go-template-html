package hooks_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	repoRoot       = "../.."
	upgradingGuide = "docs/upgrading.md"
)

var (
	publicMakeTarget = regexp.MustCompile(`(?m)^([a-zA-Z0-9_-]+):.*## `)
	makeInvocation   = regexp.MustCompile("make((?: [a-z][a-z0-9-]*)+)")
	backtickedWord   = regexp.MustCompile("`([a-z][a-z0-9-]*)`")
	configEnvTag     = regexp.MustCompile(`env:"([A-Z][A-Z0-9_]*)`)
	directRequire    = regexp.MustCompile(`(?m)^\t(\S+) \S+$`)
)

func repoFS(t *testing.T) fs.FS {
	t.Helper()

	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		t.Fatalf("open the repository root: %v", err)
	}

	t.Cleanup(func() { _ = root.Close() })

	return root.FS()
}

func readRepoFile(t *testing.T, path string) string {
	t.Helper()

	content, err := fs.ReadFile(repoFS(t), path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return string(content)
}

func repoFilesMatching(t *testing.T, pattern string) []string {
	t.Helper()

	matches, err := fs.Glob(repoFS(t), pattern)
	if err != nil {
		t.Fatalf("glob %s: %v", pattern, err)
	}

	return matches
}

func readmeAndDocs(t *testing.T) string {
	t.Helper()

	files := []string{"README.md"}

	err := fs.WalkDir(repoFS(t), "docs", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && filepath.Ext(path) == ".md" {
			files = append(files, path)
		}

		return err
	})
	if err != nil {
		t.Fatalf("list docs/: %v", err)
	}

	var corpus strings.Builder

	for _, file := range files {
		corpus.WriteString(readRepoFile(t, file))
	}

	return corpus.String()
}

func mentionedMakeTargets(corpus string) []string {
	invocations := makeInvocation.FindAllStringSubmatch(corpus, -1)
	words := backtickedWord.FindAllStringSubmatch(corpus, -1)
	targets := make([]string, 0, len(invocations)+len(words))

	for _, match := range invocations {
		targets = append(targets, strings.Fields(match[1])...)
	}

	for _, match := range words {
		targets = append(targets, match[1])
	}

	return targets
}

func mentionsWord(corpus, word string) bool {
	return regexp.MustCompile(`(^|[^A-Za-z0-9_])` + regexp.QuoteMeta(word) + `($|[^A-Za-z0-9_])`).MatchString(corpus)
}

func TestEveryMakeTargetWithADescriptionIsNamedInTheReadmeOrDocs(t *testing.T) {
	t.Parallel()

	mentioned := mentionedMakeTargets(readmeAndDocs(t))

	for _, match := range publicMakeTarget.FindAllStringSubmatch(readRepoFile(t, "Makefile"), -1) {
		if !slices.Contains(mentioned, match[1]) {
			t.Errorf("make %s is listed in `make help` but named in neither the README nor docs/", match[1])
		}
	}
}

func TestEveryEnvironmentVariableTheAppReadsIsNamedInTheReadmeOrDocs(t *testing.T) {
	t.Parallel()

	corpus := readmeAndDocs(t)

	for _, file := range repoFilesMatching(t, "internal/bootstrap/*.go") {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}

		for _, match := range configEnvTag.FindAllStringSubmatch(readRepoFile(t, file), -1) {
			if !mentionsWord(corpus, match[1]) {
				t.Errorf("%s is read in %s but named in neither the README nor docs/", match[1], filepath.Base(file))
			}
		}
	}
}

func TestEveryPinnedToolHasASectionInTheUpgradingGuide(t *testing.T) {
	t.Parallel()

	guide := readRepoFile(t, upgradingGuide)

	for _, pin := range pinnedByFile(t) {
		if !strings.Contains(guide, pin) {
			t.Errorf("%s is pinned but %s never names it", pin, upgradingGuide)
		}
	}

	for _, module := range directGoRequirements(t) {
		if !strings.Contains(guide, module) {
			t.Errorf("%s is required in go.mod but %s never names it", module, upgradingGuide)
		}
	}

	for _, pkg := range npmPackages(t) {
		if !strings.Contains(guide, pkg) {
			t.Errorf("%s is in package.json but %s never names it", pkg, upgradingGuide)
		}
	}
}

func pinnedByFile(t *testing.T) []string {
	t.Helper()

	return append(repoFilesMatching(t, "tools/*.version"), repoFilesMatching(t, "tools/*.mod")...)
}

func directGoRequirements(t *testing.T) []string {
	t.Helper()

	_, requires, _ := strings.Cut(readRepoFile(t, "go.mod"), "require (")
	direct, _, _ := strings.Cut(requires, ")")
	matches := directRequire.FindAllStringSubmatch(direct, -1)
	modules := make([]string, 0, len(matches))

	for _, match := range matches {
		modules = append(modules, match[1])
	}

	return modules
}

func npmPackages(t *testing.T) []string {
	t.Helper()

	var manifest struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}

	err := json.Unmarshal([]byte(readRepoFile(t, "package.json")), &manifest)
	if err != nil {
		t.Fatalf("parse package.json: %v", err)
	}

	packages := make([]string, 0, len(manifest.Dependencies)+len(manifest.DevDependencies))

	for name := range manifest.Dependencies {
		packages = append(packages, name)
	}

	for name := range manifest.DevDependencies {
		packages = append(packages, name)
	}

	return packages
}
