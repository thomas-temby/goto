package shellinit

import (
	"reflect"
	"strings"
	"testing"
)

func TestSupportedShells(t *testing.T) {
	want := []string{"bash", "zsh", "fish", "powershell"}
	if got := SupportedShells(); !reflect.DeepEqual(got, want) {
		t.Fatalf("SupportedShells() = %v, want %v", got, want)
	}
}

func TestScriptSupportedShells(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "powershell", "pwsh", "posh"} {
		t.Run(shell, func(t *testing.T) {
			script, err := Script(shell)
			if err != nil {
				t.Fatalf("Script(%q) returned error: %v", shell, err)
			}
			if script == "" {
				t.Fatalf("Script(%q) returned empty script", shell)
			}
			if !strings.HasSuffix(script, "\n") {
				t.Fatalf("Script(%q) did not end with a trailing newline", shell)
			}
		})
	}
}

func TestScriptUnsupportedShell(t *testing.T) {
	if _, err := Script("tcsh"); err == nil {
		t.Fatal("Script(\"tcsh\") returned nil error")
	}
}

func TestScriptMarkers(t *testing.T) {
	tests := []struct {
		name    string
		shell   string
		markers []string
	}{
		{name: "bash", shell: "bash", markers: []string{"goto()", "gt()", "command goto", "__complete", "complete -F"}},
		{name: "zsh", shell: "zsh", markers: []string{"goto()", "gt()", "command goto", "__complete", "compdef", "compadd"}},
		{name: "fish", shell: "fish", markers: []string{"function goto", "function gt", "command goto", "__complete", "complete -c goto"}},
		{name: "powershell", shell: "powershell", markers: []string{"function goto", "function gt", "Get-Command goto", "Set-Location", "__complete", "Register-ArgumentCompleter"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			script, err := Script(tt.shell)
			if err != nil {
				t.Fatalf("Script(%q) returned error: %v", tt.shell, err)
			}
			for _, marker := range tt.markers {
				if !strings.Contains(script, marker) {
					t.Fatalf("Script(%q) did not contain %q", tt.shell, marker)
				}
			}
		})
	}
}

func TestReservedSubcommands(t *testing.T) {
	tests := []struct {
		name     string
		shell    string
		reserved []string
	}{
		{name: "bash", shell: "bash", reserved: []string{"scan", "install", "__complete"}},
		{name: "zsh", shell: "zsh", reserved: []string{"scan", "install", "__complete"}},
		{name: "fish", shell: "fish", reserved: []string{"scan", "install", "__complete"}},
		{name: "powershell", shell: "powershell", reserved: []string{"'scan'", "'install'", "'__complete'"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			script, err := Script(tt.shell)
			if err != nil {
				t.Fatalf("Script(%q) returned error: %v", tt.shell, err)
			}
			for _, reserved := range tt.reserved {
				if !strings.Contains(script, reserved) {
					t.Fatalf("Script(%q) reserved list did not contain %q", tt.shell, reserved)
				}
			}
		})
	}
}
