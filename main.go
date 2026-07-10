package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/thomas-temby/goto/internal/rcinstall"
	"github.com/thomas-temby/goto/internal/scan"
	"github.com/thomas-temby/goto/internal/shellinit"
	"github.com/thomas-temby/goto/internal/store"
)

// version is the CLI version. Overridable at build time with -ldflags.
var version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		printHelp()
		return 0
	}

	switch args[0] {
	case "add":
		return cmdAdd(args[1:])
	case "remove", "rm":
		return cmdRemove(args[1:])
	case "list", "ls":
		return cmdList(args[1:])
	case "path":
		return cmdPath(args[1:])
	case "scan":
		return cmdScan(args[1:])
	case "init":
		return cmdInit(args[1:])
	case "install":
		return cmdInstall(args[1:])
	case "__complete":
		return cmdComplete(args[1:])
	case "version", "--version", "-v":
		fmt.Println(progName() + " version " + version)
		return 0
	case "help", "--help", "-h":
		printHelp()
		return 0
	default:
		fmt.Fprintf(os.Stderr, "%[1]s: unknown command %[2]q\nRun '%[1]s help' for usage.\n", progName(), args[0])
		return 1
	}
}

func openStore() (*store.Store, int) {
	s, err := store.Default()
	if err != nil {
		fmt.Fprintf(os.Stderr, "goto: %v\n", err)
		return nil, 1
	}
	return s, 0
}

func cmdAdd(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "goto: 'add' requires a name\nUsage: goto add <name> [path]")
		return 1
	}
	name := args[0]

	var target string
	if len(args) >= 2 {
		target = args[1]
	} else {
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "goto: cannot determine current directory: %v\n", err)
			return 1
		}
		target = cwd
	}

	abs, err := filepath.Abs(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "goto: invalid path %q: %v\n", target, err)
		return 1
	}

	info, err := os.Stat(abs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "goto: cannot access %q: %v\n", abs, err)
		return 1
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "goto: %q is not a directory\n", abs)
		return 1
	}

	s, code := openStore()
	if s == nil {
		return code
	}
	if err := s.Add(name, abs); err != nil {
		fmt.Fprintf(os.Stderr, "goto: %v\n", err)
		return 1
	}
	fmt.Printf("Marked %q -> %s\n", name, abs)
	return 0
}

func cmdRemove(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "goto: 'remove' requires a name\nUsage: goto remove <name>")
		return 1
	}
	name := args[0]

	s, code := openStore()
	if s == nil {
		return code
	}
	if err := s.Remove(name); err != nil {
		fmt.Fprintf(os.Stderr, "goto: %v\n", err)
		return 1
	}
	fmt.Printf("Removed mark %q\n", name)
	return 0
}

func cmdList(args []string) int {
	s, code := openStore()
	if s == nil {
		return code
	}
	marks, err := s.List()
	if err != nil {
		fmt.Fprintf(os.Stderr, "goto: %v\n", err)
		return 1
	}
	if len(marks) == 0 {
		fmt.Println("No marks yet. Add one with: goto add <name> [path]")
		return 0
	}

	sort.Slice(marks, func(i, j int) bool { return marks[i].Name < marks[j].Name })

	width := 0
	for _, m := range marks {
		if len(m.Name) > width {
			width = len(m.Name)
		}
	}
	for _, m := range marks {
		fmt.Printf("%-*s  %s\n", width, m.Name, m.Path)
	}
	return 0
}

func cmdPath(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "goto: 'path' requires a name\nUsage: goto path <name>")
		return 1
	}
	name := args[0]

	s, code := openStore()
	if s == nil {
		return code
	}
	p, err := s.Resolve(name)
	if err != nil {
		fmt.Fprintf(os.Stderr, "goto: %v\n", err)
		return 1
	}
	fmt.Println(p)
	return 0
}

func cmdInit(args []string) int {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "goto: 'init' requires a shell\nSupported: %s\n", strings.Join(shellinit.SupportedShells(), ", "))
		return 1
	}
	script, err := shellinit.Script(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "goto: %v\n", err)
		return 1
	}
	fmt.Print(script)
	return 0
}

func cmdScan(args []string) int {
	root := ""
	depth := 0
	dryRun := false

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--dry-run" || a == "-n":
			dryRun = true
		case a == "--depth" || a == "-d":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "goto: --depth requires a value")
				return 1
			}
			i++
			v, err := strconv.Atoi(args[i])
			if err != nil {
				fmt.Fprintf(os.Stderr, "goto: invalid --depth %q\n", args[i])
				return 1
			}
			depth = v
		case strings.HasPrefix(a, "--depth="):
			v, err := strconv.Atoi(strings.TrimPrefix(a, "--depth="))
			if err != nil {
				fmt.Fprintf(os.Stderr, "goto: invalid --depth %q\n", a)
				return 1
			}
			depth = v
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(os.Stderr, "goto: unknown flag %q\nUsage: goto scan [root] [--depth N] [--dry-run]\n", a)
			return 1
		default:
			if root != "" {
				fmt.Fprintf(os.Stderr, "goto: unexpected argument %q\nUsage: goto scan [root] [--depth N] [--dry-run]\n", a)
				return 1
			}
			root = a
		}
	}

	if root == "" {
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "goto: cannot determine current directory: %v\n", err)
			return 1
		}
		root = cwd
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "goto: invalid path %q: %v\n", root, err)
		return 1
	}

	s, code := openStore()
	if s == nil {
		return code
	}
	existingMarks, err := s.List()
	if err != nil {
		fmt.Fprintf(os.Stderr, "goto: %v\n", err)
		return 1
	}
	existing := make(map[string]string, len(existingMarks))
	for _, m := range existingMarks {
		existing[m.Name] = m.Path
	}

	repos, err := scan.Discover(absRoot, scan.Options{MaxDepth: depth}, existing)
	if err != nil {
		fmt.Fprintf(os.Stderr, "goto: %v\n", err)
		return 1
	}
	if len(repos) == 0 {
		fmt.Printf("No git repositories found under %s\n", absRoot)
		return 0
	}

	sort.Slice(repos, func(i, j int) bool { return repos[i].Name < repos[j].Name })

	width := 0
	for _, r := range repos {
		if len(r.Name) > width {
			width = len(r.Name)
		}
	}

	if dryRun {
		fmt.Printf("Found %d repositories under %s (dry run, nothing written):\n", len(repos), absRoot)
		for _, r := range repos {
			fmt.Printf("  %-*s  %s\n", width, r.Name, r.Path)
		}
		return 0
	}

	entries := make([]store.Mark, len(repos))
	for i, r := range repos {
		entries[i] = store.Mark{Name: r.Name, Path: r.Path}
	}
	added, updated, err := s.AddMany(entries)
	if err != nil {
		fmt.Fprintf(os.Stderr, "goto: %v\n", err)
		return 1
	}

	for _, r := range repos {
		fmt.Printf("  %-*s  %s\n", width, r.Name, r.Path)
	}
	fmt.Printf("Marked %d repositories under %s (%d added, %d updated, %d unchanged)\n",
		len(repos), absRoot, len(added), len(updated), len(repos)-len(added)-len(updated))
	return 0
}

func cmdInstall(args []string) int {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "goto: 'install' requires a shell\nSupported: %s\n", strings.Join(shellinit.SupportedShells(), ", "))
		return 1
	}
	shell := args[0]
	path, changed, err := rcinstall.Install(shell)
	if err != nil {
		fmt.Fprintf(os.Stderr, "goto: %v\n", err)
		return 1
	}
	if changed {
		fmt.Printf("Installed goto shell integration into %s\n", path)
		fmt.Println("Open a new shell (or reload the file) to activate it.")
	} else {
		fmt.Printf("goto shell integration already present in %s\n", path)
	}
	return 0
}

func cmdComplete(args []string) int {
	prefix := ""
	if len(args) > 0 {
		prefix = args[0]
	}

	s, err := store.Default()
	if err != nil {
		return 0
	}
	marks, err := s.List()
	if err != nil {
		return 0
	}
	names := make([]string, 0, len(marks))
	for _, m := range marks {
		if prefix == "" || strings.HasPrefix(m.Name, prefix) {
			names = append(names, m.Name)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Println(n)
	}
	return 0
}

// with any executable extension stripped, so help text mirrors the alias used.
func progName() string {
	name := filepath.Base(os.Args[0])
	if ext := filepath.Ext(name); ext != "" {
		name = strings.TrimSuffix(name, ext)
	}
	if name == "" || name == "." {
		return "goto"
	}
	return name
}

func printHelp() {
	n := progName()
	fmt.Printf(`%[1]s - jump to marked directories by name

Usage:
  %[1]s <name>              Jump to the directory marked <name> (requires shell integration)
  %[1]s add <name> [path]   Mark a directory (defaults to the current directory)
  %[1]s remove <name>       Remove a mark (alias: rm)
  %[1]s list                List all marks (alias: ls)
  %[1]s path <name>         Print the resolved path for <name>
  %[1]s scan [root]          Find git repos under root and mark each by name
  %[1]s init <shell>         Print shell integration for bash|zsh|fish|powershell
  %[1]s install <shell>      Write shell integration into your startup file (persistent)
  %[1]s version             Print the version
  %[1]s help                Show this help

'goto' and its short alias 'gt' are interchangeable once shell integration is enabled.

Shell integration (enables '%[1]s <name>' to change your directory):
  bash/zsh:   eval "$(goto init bash)"    # add to ~/.bashrc or ~/.zshrc
  fish:       goto init fish | source     # add to ~/.config/fish/config.fish
  powershell: goto init powershell | Out-String | Invoke-Expression   # add to $PROFILE

Config is stored in ~/.goto/marks.json
`, n)
}
