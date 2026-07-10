// Package rcinstall persists the goto shell integration into a shell's startup
// file so it is loaded automatically in every new shell.
package rcinstall

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	startMarker = "# >>> goto shell integration >>>"
	endMarker   = "# <<< goto shell integration <<<"
)

var supportedShells = []string{"bash", "zsh", "fish", "powershell"}

// Install ensures the goto shell integration is present in the startup file for
// the given shell (bash, zsh, fish, powershell). It returns the path of the
// file it manages, whether the file was changed (false if already installed),
// and any error.
func Install(shell string) (path string, changed bool, err error) {
	normalized, err := normalizeShell(shell)
	if err != nil {
		return "", false, err
	}
	path, err = startupFile(normalized)
	if err != nil {
		return "", false, err
	}

	content, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return path, false, err
	}
	if strings.Contains(string(content), startMarker) {
		return path, false, nil
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return path, false, err
	}

	block := managedBlock(integrationLine(normalized))
	prefix := ""
	if len(content) > 0 && !strings.HasSuffix(string(content), "\n") {
		prefix = "\n"
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return path, false, err
	}
	defer file.Close()

	if _, err := file.WriteString(prefix + block); err != nil {
		return path, false, err
	}
	return path, true, nil
}

// Uninstall removes the managed goto integration block from the shell's startup
// file. It returns the file path, whether it was changed, and any error.
func Uninstall(shell string) (path string, changed bool, err error) {
	normalized, err := normalizeShell(shell)
	if err != nil {
		return "", false, err
	}
	path, err = startupFile(normalized)
	if err != nil {
		return "", false, err
	}

	content, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return path, false, nil
	}
	if err != nil {
		return path, false, err
	}

	rewritten, changed := removeManagedBlock(string(content))
	if !changed {
		return path, false, nil
	}

	if err := writeFileAtomic(path, []byte(rewritten), 0o644); err != nil {
		return path, false, err
	}
	return path, true, nil
}

func normalizeShell(shell string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(shell))
	switch normalized {
	case "bash", "zsh", "fish", "powershell":
		return normalized, nil
	case "pwsh", "posh":
		return "powershell", nil
	default:
		return "", fmt.Errorf("unsupported shell %q (supported: %s)", shell, strings.Join(supportedShells, ", "))
	}
}

func startupFile(shell string) (string, error) {
	normalized, err := normalizeShell(shell)
	if err != nil {
		return "", err
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	switch normalized {
	case "bash":
		return filepath.Join(home, ".bashrc"), nil
	case "zsh":
		return filepath.Join(home, ".zshrc"), nil
	case "fish":
		return filepath.Join(home, ".config", "fish", "config.fish"), nil
	case "powershell":
		if path := powershellProfilePath(); path != "" {
			return path, nil
		}
		if runtime.GOOS == "windows" {
			return filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1"), nil
		}
		return filepath.Join(home, ".config", "powershell", "Microsoft.PowerShell_profile.ps1"), nil
	default:
		return "", fmt.Errorf("unsupported shell %q (supported: %s)", shell, strings.Join(supportedShells, ", "))
	}
}

func integrationLine(shell string) string {
	switch shell {
	case "bash":
		return `eval "$(goto init bash)"`
	case "zsh":
		return `eval "$(goto init zsh)"`
	case "fish":
		return "goto init fish | source"
	case "powershell":
		return "goto init powershell | Out-String | Invoke-Expression"
	default:
		return ""
	}
}

func managedBlock(line string) string {
	return startMarker + "\n" + line + "\n" + endMarker + "\n"
}

func powershellProfilePath() string {
	for _, exe := range []string{"pwsh", "powershell"} {
		out, err := exec.Command(exe, "-NoProfile", "-NoLogo", "-Command", "$PROFILE.CurrentUserAllHosts").Output()
		if err != nil {
			continue
		}
		if path := strings.TrimSpace(string(out)); path != "" {
			return path
		}
	}
	return ""
}

func removeManagedBlock(content string) (string, bool) {
	if !strings.Contains(content, startMarker) {
		return content, false
	}

	lines := strings.SplitAfter(content, "\n")
	start := -1
	end := -1
	for i, line := range lines {
		if trimLineEnding(line) == startMarker {
			start = i
			break
		}
	}
	if start == -1 {
		return content, false
	}
	for i := start; i < len(lines); i++ {
		if trimLineEnding(lines[i]) == endMarker {
			end = i
			break
		}
	}
	if end == -1 {
		return content, false
	}

	removeEnd := end + 1
	if removeEnd < len(lines) && strings.TrimSpace(trimLineEnding(lines[removeEnd])) == "" {
		removeEnd++
	}

	var builder strings.Builder
	for _, line := range lines[:start] {
		builder.WriteString(line)
	}
	for _, line := range lines[removeEnd:] {
		builder.WriteString(line)
	}
	return builder.String(), true
}

func trimLineEnding(line string) string {
	line = strings.TrimSuffix(line, "\n")
	line = strings.TrimSuffix(line, "\r")
	return line
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".goto-rc-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
