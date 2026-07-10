package rcinstall

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setTestHome(t *testing.T) string {
	t.Helper()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOMEDRIVE", "")
	t.Setenv("HOMEPATH", "")
	return home
}

func TestInstallBashCreatesManagedBlock(t *testing.T) {
	home := setTestHome(t)

	path, changed, err := Install("BaSh")
	if err != nil {
		t.Fatalf("Install(bash) error = %v", err)
	}
	if !changed {
		t.Fatal("Install(bash) changed = false, want true")
	}
	wantPath := filepath.Join(home, ".bashrc")
	if path != wantPath {
		t.Fatalf("Install(bash) path = %q, want %q", path, wantPath)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	text := string(content)
	if !strings.Contains(text, startMarker) || !strings.Contains(text, endMarker) {
		t.Fatalf("installed content missing managed markers:\n%s", text)
	}
	if !strings.Contains(text, `eval "$(goto init bash)"`) {
		t.Fatalf("installed content missing bash init line:\n%s", text)
	}
}

func TestInstallBashIsIdempotent(t *testing.T) {
	setTestHome(t)

	path, changed, err := Install("bash")
	if err != nil {
		t.Fatalf("first Install(bash) error = %v", err)
	}
	if !changed {
		t.Fatal("first Install(bash) changed = false, want true")
	}

	path2, changed, err := Install("bash")
	if err != nil {
		t.Fatalf("second Install(bash) error = %v", err)
	}
	if changed {
		t.Fatal("second Install(bash) changed = true, want false")
	}
	if path2 != path {
		t.Fatalf("second Install(bash) path = %q, want %q", path2, path)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	if count := strings.Count(string(content), startMarker); count != 1 {
		t.Fatalf("start marker count = %d, want 1; content:\n%s", count, content)
	}
}

func TestInstallFishCreatesNestedConfig(t *testing.T) {
	home := setTestHome(t)

	path, changed, err := Install("fish")
	if err != nil {
		t.Fatalf("Install(fish) error = %v", err)
	}
	if !changed {
		t.Fatal("Install(fish) changed = false, want true")
	}
	wantPath := filepath.Join(home, ".config", "fish", "config.fish")
	if path != wantPath {
		t.Fatalf("Install(fish) path = %q, want %q", path, wantPath)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	if !strings.Contains(string(content), "goto init fish | source") {
		t.Fatalf("installed content missing fish init line:\n%s", content)
	}
}

func TestInstallUninstallZshAndFishAreIdempotent(t *testing.T) {
	tests := []struct {
		shell    string
		path     func(string) string
		initLine string
	}{
		{
			shell:    "zsh",
			path:     func(home string) string { return filepath.Join(home, ".zshrc") },
			initLine: `eval "$(goto init zsh)"`,
		},
		{
			shell:    "fish",
			path:     func(home string) string { return filepath.Join(home, ".config", "fish", "config.fish") },
			initLine: "goto init fish | source",
		},
	}

	for _, tt := range tests {
		t.Run(tt.shell, func(t *testing.T) {
			home := setTestHome(t)

			path, changed, err := Install(tt.shell)
			if err != nil {
				t.Fatalf("Install(%s) error = %v", tt.shell, err)
			}
			if !changed {
				t.Fatalf("Install(%s) changed = false, want true", tt.shell)
			}
			if wantPath := tt.path(home); path != wantPath {
				t.Fatalf("Install(%s) path = %q, want %q", tt.shell, path, wantPath)
			}

			path2, changed, err := Install(tt.shell)
			if err != nil {
				t.Fatalf("second Install(%s) error = %v", tt.shell, err)
			}
			if changed {
				t.Fatalf("second Install(%s) changed = true, want false", tt.shell)
			}
			if path2 != path {
				t.Fatalf("second Install(%s) path = %q, want %q", tt.shell, path2, path)
			}

			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile(%q) error = %v", path, err)
			}
			text := string(content)
			if count := strings.Count(text, startMarker); count != 1 {
				t.Fatalf("start marker count = %d, want 1; content:\n%s", count, text)
			}
			if !strings.Contains(text, tt.initLine) {
				t.Fatalf("installed content missing init line %q:\n%s", tt.initLine, text)
			}

			_, changed, err = Uninstall(tt.shell)
			if err != nil {
				t.Fatalf("Uninstall(%s) error = %v", tt.shell, err)
			}
			if !changed {
				t.Fatalf("Uninstall(%s) changed = false, want true", tt.shell)
			}
			content, err = os.ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile(%q) error = %v", path, err)
			}
			if strings.Contains(string(content), startMarker) || strings.Contains(string(content), tt.initLine) {
				t.Fatalf("managed block was not removed:\n%s", content)
			}

			_, changed, err = Uninstall(tt.shell)
			if err != nil {
				t.Fatalf("second Uninstall(%s) error = %v", tt.shell, err)
			}
			if changed {
				t.Fatalf("second Uninstall(%s) changed = true, want false", tt.shell)
			}
		})
	}
}

func TestUninstallBashRemovesManagedBlock(t *testing.T) {
	setTestHome(t)

	path, changed, err := Install("bash")
	if err != nil {
		t.Fatalf("Install(bash) error = %v", err)
	}
	if !changed {
		t.Fatal("Install(bash) changed = false, want true")
	}

	path2, changed, err := Uninstall("bash")
	if err != nil {
		t.Fatalf("Uninstall(bash) error = %v", err)
	}
	if !changed {
		t.Fatal("Uninstall(bash) changed = false, want true")
	}
	if path2 != path {
		t.Fatalf("Uninstall(bash) path = %q, want %q", path2, path)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	text := string(content)
	if strings.Contains(text, startMarker) || strings.Contains(text, `eval "$(goto init bash)"`) {
		t.Fatalf("managed block was not removed:\n%s", text)
	}

	_, changed, err = Uninstall("bash")
	if err != nil {
		t.Fatalf("second Uninstall(bash) error = %v", err)
	}
	if changed {
		t.Fatal("second Uninstall(bash) changed = true, want false")
	}
}

func TestUnsupportedShellReturnsError(t *testing.T) {
	setTestHome(t)

	_, _, err := Install("xonsh")
	if err == nil {
		t.Fatal("Install(xonsh) error = nil, want unsupported shell error")
	}
	if got := err.Error(); !strings.Contains(got, `unsupported shell "xonsh"`) ||
		!strings.Contains(got, "supported: bash, zsh, fish, powershell") {
		t.Fatalf("Install(xonsh) error = %q, want unsupported shell details", got)
	}
}

func TestInstallAppendsWithoutClobberingExistingContent(t *testing.T) {
	home := setTestHome(t)
	path := filepath.Join(home, ".bashrc")
	if err := os.WriteFile(path, []byte("existing content"), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", path, err)
	}

	installedPath, changed, err := Install("bash")
	if err != nil {
		t.Fatalf("Install(bash) error = %v", err)
	}
	if !changed {
		t.Fatal("Install(bash) changed = false, want true")
	}
	if installedPath != path {
		t.Fatalf("Install(bash) path = %q, want %q", installedPath, path)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	wantPrefix := "existing content\n" + managedBlock(`eval "$(goto init bash)"`)
	if string(content) != wantPrefix {
		t.Fatalf("installed content = %q, want %q", content, wantPrefix)
	}
}

func TestStartupFilePowerShellReturnsPath(t *testing.T) {
	setTestHome(t)

	path, err := startupFile("powershell")
	if err != nil {
		t.Fatalf("startupFile(powershell) error = %v", err)
	}
	if strings.TrimSpace(path) == "" {
		t.Fatal("startupFile(powershell) returned an empty path")
	}
}
