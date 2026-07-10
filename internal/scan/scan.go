// Package scan discovers git repositories under a directory tree and proposes
// unique mark names for them.
package scan

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// Repo is a discovered git repository with its proposed mark name.
type Repo struct {
	Name string
	Path string
}

// Options controls repository discovery.
type Options struct {
	// MaxDepth limits how many directory levels below root are searched.
	// A value <= 0 means unlimited depth.
	MaxDepth int
}

// Discover walks root and returns the git repositories found beneath it (and
// root itself if it is a repo). Each returned Repo has a unique Name that does
// not collide with any name in existing (mapping name -> path) nor with any
// other returned repo. When a repo's base directory name is already taken by a
// different path, the name is disambiguated using parent path segments.
func Discover(root string, opts Options, existing map[string]string) ([]Repo, error) {
	repoDirs, err := findRepoDirs(root, opts.MaxDepth)
	if err != nil {
		return nil, err
	}
	return assignNames(repoDirs, existing), nil
}

func findRepoDirs(root string, maxDepth int) ([]string, error) {
	absRoot, err := cleanAbs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve root %q: %w", root, err)
	}

	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, fmt.Errorf("stat root %q: %w", absRoot, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("root %q is not a directory", absRoot)
	}

	var repos []string
	err = filepath.WalkDir(absRoot, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			if os.IsPermission(walkErr) {
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			return walkErr
		}
		if !d.IsDir() {
			return nil
		}

		if d.Name() == ".git" {
			return filepath.SkipDir
		}

		depth, err := depthBelow(absRoot, path)
		if err != nil {
			return err
		}
		if maxDepth > 0 && depth > maxDepth {
			return filepath.SkipDir
		}

		cleanPath, err := cleanAbs(path)
		if err != nil {
			return err
		}
		if hasGitEntry(cleanPath) {
			repos = append(repos, cleanPath)
			return filepath.SkipDir
		}

		if maxDepth > 0 && depth >= maxDepth {
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return repos, nil
}

func hasGitEntry(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil
}

func assignNames(paths []string, existing map[string]string) []Repo {
	normalizedExisting := make(map[string]string, len(existing))
	namesByPath := make(map[string][]string)
	for name, path := range existing {
		cleanPath, err := cleanAbs(path)
		if err != nil {
			cleanPath = filepath.Clean(path)
		}
		normalizedExisting[name] = cleanPath
		namesByPath[cleanPath] = append(namesByPath[cleanPath], name)
	}
	for path := range namesByPath {
		sort.Strings(namesByPath[path])
	}

	repos := make([]Repo, 0, len(paths))
	used := make(map[string]string, len(paths))
	for _, path := range paths {
		cleanPath, err := cleanAbs(path)
		if err != nil {
			cleanPath = filepath.Clean(path)
		}

		baseName := sanitizeName(filepath.Base(cleanPath))
		if existingNames := namesByPath[cleanPath]; len(existingNames) > 0 {
			name := chooseExistingName(existingNames, baseName)
			repos = append(repos, Repo{Name: name, Path: cleanPath})
			used[name] = cleanPath
			continue
		}

		name := proposeName(cleanPath, normalizedExisting, used)
		repos = append(repos, Repo{Name: name, Path: cleanPath})
		used[name] = cleanPath
	}
	return repos
}

func chooseExistingName(names []string, preferred string) string {
	for _, name := range names {
		if name == preferred {
			return name
		}
	}
	return names[0]
}

func proposeName(repoPath string, existing, used map[string]string) string {
	segments := pathSegments(repoPath)
	base := filepath.Base(repoPath)
	if len(segments) > 0 {
		base = segments[len(segments)-1]
	}

	candidate := sanitizeName(base)
	if isNameAvailable(candidate, repoPath, existing, used) {
		return candidate
	}

	for parentCount := 1; parentCount < len(segments); parentCount++ {
		start := len(segments) - parentCount - 1
		parts := append([]string{}, segments[start:]...)
		candidate = sanitizeName(strings.Join(parts, "-"))
		if isNameAvailable(candidate, repoPath, existing, used) {
			return candidate
		}
	}

	stem := candidate
	if stem == "" {
		stem = sanitizeName(base)
	}
	for suffix := 2; ; suffix++ {
		candidate = fmt.Sprintf("%s-%d", stem, suffix)
		if isNameAvailable(candidate, repoPath, existing, used) {
			return candidate
		}
	}
}

func isNameAvailable(name, repoPath string, existing, used map[string]string) bool {
	if path, ok := used[name]; ok && path != repoPath {
		return false
	}
	if path, ok := existing[name]; ok && path != repoPath {
		return false
	}
	return true
}

func sanitizeName(name string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '.' {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteRune('-')
			lastDash = true
		}
	}

	sanitized := strings.Trim(b.String(), "-")
	if sanitized == "" {
		return "repo"
	}
	return sanitized
}

func pathSegments(path string) []string {
	cleanPath := filepath.Clean(path)
	volume := filepath.VolumeName(cleanPath)
	withoutVolume := strings.TrimPrefix(cleanPath, volume)
	withoutVolume = strings.Trim(withoutVolume, string(filepath.Separator))
	if withoutVolume == "" {
		return nil
	}
	return strings.Split(withoutVolume, string(filepath.Separator))
}

func depthBelow(root, path string) (int, error) {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return 0, err
	}
	if rel == "." {
		return 0, nil
	}
	return len(strings.Split(rel, string(filepath.Separator))), nil
}

func cleanAbs(path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.Clean(absPath), nil
}
