package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tempHome(t *testing.T) string {
	t.Helper()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	return home
}

func TestDefaultCreatesDir(t *testing.T) {
	home := tempHome(t)

	s, err := Default()
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}

	wantDir := filepath.Join(home, ".goto")
	if s.dir != wantDir {
		t.Fatalf("Default().dir = %q, want %q", s.dir, wantDir)
	}
	if s.file != filepath.Join(wantDir, "marks.json") {
		t.Fatalf("Default().file = %q, want %q", s.file, filepath.Join(wantDir, "marks.json"))
	}

	info, err := os.Stat(wantDir)
	if err != nil {
		t.Fatalf("stat config dir: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("config path is not a directory")
	}
}

func TestAddThenResolve(t *testing.T) {
	home := tempHome(t)
	s, err := Default()
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}

	want := filepath.Join(home, "project")
	if err := s.Add("work", want); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	got, err := s.Resolve("work")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if got != want {
		t.Fatalf("Resolve() = %q, want %q", got, want)
	}
}

func TestAddUpsertOverwrites(t *testing.T) {
	home := tempHome(t)
	s, err := Default()
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}

	first := filepath.Join(home, "first")
	second := filepath.Join(home, "second")
	if err := s.Add("work", first); err != nil {
		t.Fatalf("Add(first) error = %v", err)
	}
	if err := s.Add("work", second); err != nil {
		t.Fatalf("Add(second) error = %v", err)
	}

	got, err := s.Resolve("work")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if got != second {
		t.Fatalf("Resolve() = %q, want %q", got, second)
	}

	marks, err := s.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(marks) != 1 {
		t.Fatalf("List() returned %d marks, want 1", len(marks))
	}
}

func TestRemoveExistingAndMissing(t *testing.T) {
	home := tempHome(t)
	s, err := Default()
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}

	if err := s.Add("work", filepath.Join(home, "project")); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if err := s.Remove("work"); err != nil {
		t.Fatalf("Remove(existing) error = %v", err)
	}

	if _, err := s.Resolve("work"); err == nil {
		t.Fatalf("Resolve(removed) error = nil, want not found")
	}

	err = s.Remove("missing")
	if err == nil {
		t.Fatalf("Remove(missing) error = nil, want not found")
	}
	if got, want := err.Error(), `mark "missing" not found`; got != want {
		t.Fatalf("Remove(missing) error = %q, want %q", got, want)
	}
}

func TestListReturnsAll(t *testing.T) {
	home := tempHome(t)
	s, err := Default()
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}

	want := map[string]string{
		"alpha": filepath.Join(home, "alpha"),
		"beta":  filepath.Join(home, "beta"),
	}
	for name, path := range want {
		if err := s.Add(name, path); err != nil {
			t.Fatalf("Add(%q) error = %v", name, err)
		}
	}

	marks, err := s.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(marks) != len(want) {
		t.Fatalf("List() returned %d marks, want %d", len(marks), len(want))
	}
	for _, mark := range marks {
		if want[mark.Name] != mark.Path {
			t.Fatalf("List() returned mark %q -> %q, want %q", mark.Name, mark.Path, want[mark.Name])
		}
		delete(want, mark.Name)
	}
	if len(want) != 0 {
		t.Fatalf("List() missing marks: %v", want)
	}
}

func TestPersistenceAcrossFreshDefault(t *testing.T) {
	home := tempHome(t)
	s, err := Default()
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}

	want := filepath.Join(home, "project")
	if err := s.Add("work", want); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	fresh, err := Default()
	if err != nil {
		t.Fatalf("fresh Default() error = %v", err)
	}
	got, err := fresh.Resolve("work")
	if err != nil {
		t.Fatalf("fresh Resolve() error = %v", err)
	}
	if got != want {
		t.Fatalf("fresh Resolve() = %q, want %q", got, want)
	}
}

func TestInvalidNameRejected(t *testing.T) {
	tempHome(t)
	s, err := Default()
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}

	invalidNames := []string{
		"",
		"has space",
		"tab\tname",
		"slash/name",
		`back\slash`,
		"colon:name",
		"bang!",
	}
	for _, name := range invalidNames {
		t.Run(name, func(t *testing.T) {
			if err := s.Add(name, "path"); err == nil {
				t.Fatalf("Add(%q) error = nil, want invalid name error", name)
			}
		})
	}

	if err := s.Add("Letters-123_.", "path"); err != nil {
		t.Fatalf("Add(valid) error = %v", err)
	}
}

func TestInvalidJSONReturnsWrappedError(t *testing.T) {
	home := tempHome(t)
	s, err := Default()
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}

	if err := os.WriteFile(filepath.Join(home, ".goto", "marks.json"), []byte("{invalid"), 0o644); err != nil {
		t.Fatalf("write corrupt marks file: %v", err)
	}

	_, err = s.List()
	if err == nil {
		t.Fatalf("List() error = nil, want parse error")
	}
	if !strings.Contains(err.Error(), "parse marks") {
		t.Fatalf("List() error = %q, want parse marks context", err)
	}
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("List() error = %v, want wrapped json.SyntaxError", err)
	}
}
