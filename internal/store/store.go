package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"unicode"
)

// Mark is a named directory bookmark.
type Mark struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Store manages the collection of marks persisted under ~/.goto.
type Store struct {
	dir  string
	file string
}

// Default returns a Store backed by ~/.goto/marks.json, creating the
// directory if it does not exist.
func Default() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("get user home: %w", err)
	}

	dir := filepath.Join(home, ".goto")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create config directory: %w", err)
	}

	return &Store{
		dir:  dir,
		file: filepath.Join(dir, "marks.json"),
	}, nil
}

// Add creates or updates the mark called name pointing at path.
func (s *Store) Add(name, path string) error {
	if err := validateName(name); err != nil {
		return err
	}

	marks, err := s.load()
	if err != nil {
		return err
	}

	for i := range marks {
		if marks[i].Name == name {
			marks[i].Path = path
			return s.save(marks)
		}
	}

	marks = append(marks, Mark{Name: name, Path: path})
	return s.save(marks)
}

// AddMany upserts multiple marks in a single load/save cycle. It returns the
// names that were newly added and the names of existing marks whose path
// changed. All names are validated before any change is persisted.
func (s *Store) AddMany(entries []Mark) (added, updated []string, err error) {
	for _, e := range entries {
		if verr := validateName(e.Name); verr != nil {
			return nil, nil, verr
		}
	}

	marks, err := s.load()
	if err != nil {
		return nil, nil, err
	}

	index := make(map[string]int, len(marks))
	for i, m := range marks {
		index[m.Name] = i
	}

	for _, e := range entries {
		if i, ok := index[e.Name]; ok {
			if marks[i].Path != e.Path {
				marks[i].Path = e.Path
				updated = append(updated, e.Name)
			}
			continue
		}
		marks = append(marks, Mark{Name: e.Name, Path: e.Path})
		index[e.Name] = len(marks) - 1
		added = append(added, e.Name)
	}

	if len(added) == 0 && len(updated) == 0 {
		return added, updated, nil
	}
	if err := s.save(marks); err != nil {
		return nil, nil, err
	}
	return added, updated, nil
}

// Remove deletes the mark called name.
func (s *Store) Remove(name string) error {
	marks, err := s.load()
	if err != nil {
		return err
	}

	for i := range marks {
		if marks[i].Name == name {
			marks = append(marks[:i], marks[i+1:]...)
			return s.save(marks)
		}
	}

	return notFound(name)
}

// List returns all marks.
func (s *Store) List() ([]Mark, error) {
	marks, err := s.load()
	if err != nil {
		return nil, err
	}

	out := make([]Mark, len(marks))
	copy(out, marks)
	return out, nil
}

// Resolve returns the absolute path for the mark called name.
func (s *Store) Resolve(name string) (string, error) {
	marks, err := s.load()
	if err != nil {
		return "", err
	}

	for _, mark := range marks {
		if mark.Name == name {
			return mark.Path, nil
		}
	}

	return "", notFound(name)
}

func (s *Store) load() ([]Mark, error) {
	data, err := os.ReadFile(s.file)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read marks: %w", err)
	}

	var marks []Mark
	if err := json.Unmarshal(data, &marks); err != nil {
		return nil, fmt.Errorf("parse marks: %w", err)
	}
	return marks, nil
}

func (s *Store) save(marks []Mark) error {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	data, err := json.MarshalIndent(marks, "", "  ")
	if err != nil {
		return fmt.Errorf("encode marks: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(s.dir, ".marks-*.json.tmp")
	if err != nil {
		return fmt.Errorf("create temp marks file: %w", err)
	}
	tmpName := tmp.Name()
	defer func() {
		_ = os.Remove(tmpName)
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp marks file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp marks file: %w", err)
	}
	if err := os.Rename(tmpName, s.file); err != nil {
		return fmt.Errorf("replace marks file: %w", err)
	}

	return nil
}

func validateName(name string) error {
	if name == "" {
		return fmt.Errorf("invalid mark name %q: must not be empty", name)
	}

	for _, r := range name {
		if r == '/' || r == '\\' || unicode.IsSpace(r) {
			return fmt.Errorf("invalid mark name %q: use only letters, digits, '-', '_', and '.'", name)
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			continue
		}
		switch r {
		case '-', '_', '.':
			continue
		default:
			return fmt.Errorf("invalid mark name %q: use only letters, digits, '-', '_', and '.'", name)
		}
	}

	return nil
}

func notFound(name string) error {
	return fmt.Errorf("mark %q not found", name)
}
