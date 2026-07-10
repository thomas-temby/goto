package scan

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func makeRepo(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(path, ".git"), 0o755); err != nil {
		t.Fatalf("create fake repo %q: %v", path, err)
	}
	return cleanPathForTest(t, path)
}

func cleanPathForTest(t *testing.T, path string) string {
	t.Helper()
	absPath, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("abs %q: %v", path, err)
	}
	return filepath.Clean(absPath)
}

func reposByPath(repos []Repo) map[string]Repo {
	out := make(map[string]Repo, len(repos))
	for _, repo := range repos {
		out[repo.Path] = repo
	}
	return out
}

func TestDiscoverFindsRootRepo(t *testing.T) {
	root := t.TempDir()
	rootPath := makeRepo(t, root)

	repos, err := Discover(root, Options{}, nil)
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}
	if len(repos) != 1 {
		t.Fatalf("Discover() returned %d repos, want 1: %#v", len(repos), repos)
	}
	if repos[0].Path != rootPath {
		t.Fatalf("Repo.Path = %q, want %q", repos[0].Path, rootPath)
	}
	if repos[0].Name != filepath.Base(rootPath) {
		t.Fatalf("Repo.Name = %q, want %q", repos[0].Name, filepath.Base(rootPath))
	}
}

func TestDiscoverFindsNestedRepos(t *testing.T) {
	root := t.TempDir()
	first := makeRepo(t, filepath.Join(root, "alpha"))
	second := filepath.Join(root, "teams", "beta")
	if err := os.MkdirAll(filepath.Dir(second), 0o755); err != nil {
		t.Fatalf("create parent: %v", err)
	}
	second = makeRepo(t, second)

	repos, err := Discover(root, Options{}, nil)
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}
	got := reposByPath(repos)
	if len(got) != 2 {
		t.Fatalf("Discover() returned %d repos, want 2: %#v", len(got), repos)
	}
	if _, ok := got[first]; !ok {
		t.Fatalf("Discover() missing repo %q", first)
	}
	if _, ok := got[second]; !ok {
		t.Fatalf("Discover() missing repo %q", second)
	}
}

func TestDiscoverDoesNotDescendIntoRepo(t *testing.T) {
	root := t.TempDir()
	parent := makeRepo(t, filepath.Join(root, "parent"))
	nested := makeRepo(t, filepath.Join(root, "parent", "submodule"))
	outside := makeRepo(t, filepath.Join(root, "outside"))

	repos, err := Discover(root, Options{}, nil)
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}
	got := reposByPath(repos)
	if len(got) != 2 {
		t.Fatalf("Discover() returned %d repos, want 2: %#v", len(got), repos)
	}
	if _, ok := got[parent]; !ok {
		t.Fatalf("Discover() missing parent repo %q", parent)
	}
	if _, ok := got[outside]; !ok {
		t.Fatalf("Discover() missing outside repo %q", outside)
	}
	if _, ok := got[nested]; ok {
		t.Fatalf("Discover() returned nested repo %q inside discovered repo", nested)
	}
}

func TestDiscoverMaxDepth(t *testing.T) {
	root := t.TempDir()
	depthOne := makeRepo(t, filepath.Join(root, "one"))
	depthTwo := makeRepo(t, filepath.Join(root, "group", "two"))

	repos, err := Discover(root, Options{MaxDepth: 1}, nil)
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}
	got := reposByPath(repos)
	if len(got) != 1 {
		t.Fatalf("Discover() returned %d repos, want 1: %#v", len(got), repos)
	}
	if _, ok := got[depthOne]; !ok {
		t.Fatalf("Discover() missing depth-one repo %q", depthOne)
	}
	if _, ok := got[depthTwo]; ok {
		t.Fatalf("Discover() returned depth-two repo %q despite MaxDepth=1", depthTwo)
	}
}

func TestDiscoverDisambiguatesNameCollisions(t *testing.T) {
	root := t.TempDir()
	first := makeRepo(t, filepath.Join(root, "one", "project"))
	second := makeRepo(t, filepath.Join(root, "two", "project"))

	repos, err := Discover(root, Options{}, nil)
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}
	got := reposByPath(repos)
	if len(got) != 2 {
		t.Fatalf("Discover() returned %d repos, want 2: %#v", len(got), repos)
	}
	if got[first].Name != "project" {
		t.Fatalf("first repo name = %q, want project", got[first].Name)
	}
	if got[second].Name != "two-project" {
		t.Fatalf("second repo name = %q, want two-project", got[second].Name)
	}
	if got[first].Name == got[second].Name {
		t.Fatalf("collision was not disambiguated: %#v", repos)
	}
}

func TestDiscoverReusesExistingNameForSamePath(t *testing.T) {
	root := t.TempDir()
	repoPath := makeRepo(t, filepath.Join(root, "team", "project"))

	repos, err := Discover(root, Options{}, map[string]string{
		"custom-name": repoPath,
	})
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}
	if len(repos) != 1 {
		t.Fatalf("Discover() returned %d repos, want 1: %#v", len(repos), repos)
	}
	if repos[0].Name != "custom-name" {
		t.Fatalf("Repo.Name = %q, want existing name custom-name", repos[0].Name)
	}
}

func TestDiscoverSanitizesNames(t *testing.T) {
	root := t.TempDir()
	repoPath := makeRepo(t, filepath.Join(root, "repo name@#$"))

	repos, err := Discover(root, Options{}, nil)
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}
	if len(repos) != 1 {
		t.Fatalf("Discover() returned %d repos, want 1: %#v", len(repos), repos)
	}
	if repos[0].Path != repoPath {
		t.Fatalf("Repo.Path = %q, want %q", repos[0].Path, repoPath)
	}
	if repos[0].Name != "repo-name" {
		t.Fatalf("Repo.Name = %q, want repo-name", repos[0].Name)
	}
	if !regexp.MustCompile(`^[A-Za-z0-9._-]+$`).MatchString(repos[0].Name) {
		t.Fatalf("Repo.Name = %q contains invalid mark characters", repos[0].Name)
	}
}

func TestDiscoverFindsGitFileEntry(t *testing.T) {
	root := t.TempDir()
	repoPath := filepath.Join(root, "worktree")
	if err := os.MkdirAll(repoPath, 0o755); err != nil {
		t.Fatalf("create repo dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, ".git"), []byte("gitdir: ../.git/worktrees/worktree\n"), 0o644); err != nil {
		t.Fatalf("create .git file: %v", err)
	}
	repoPath = cleanPathForTest(t, repoPath)

	repos, err := Discover(root, Options{}, nil)
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}
	if len(repos) != 1 {
		t.Fatalf("Discover() returned %d repos, want 1: %#v", len(repos), repos)
	}
	if repos[0].Path != repoPath {
		t.Fatalf("Repo.Path = %q, want %q", repos[0].Path, repoPath)
	}
}

func TestDiscoverNonExistentRootReturnsError(t *testing.T) {
	root := filepath.Join(t.TempDir(), "missing")

	_, err := Discover(root, Options{}, nil)
	if err == nil {
		t.Fatal("Discover() error = nil, want error")
	}
}
