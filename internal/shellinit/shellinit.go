package shellinit

import (
	"fmt"
	"strings"
)

var supportedShells = []string{"bash", "zsh", "fish", "powershell"}

const posixFunctionTemplate = `%s() {
  if [ "$#" -eq 0 ]; then
    command goto "$@"
    return $?
  fi

  case "$1" in
    add|remove|rm|list|ls|path|init|scan|install|version|help|__complete|-h|--help|-v|--version)
      command goto "$@"
      return $?
      ;;
  esac

  local dir
  dir="$(command goto path "$1")"
  local status=$?
  if [ "$status" -ne 0 ]; then
    return "$status"
  fi

  cd "$dir"
}
`

const fishFunctionTemplate = `function %s
    if test (count $argv) -eq 0
        command goto $argv
        return $status
    end

    switch $argv[1]
        case add remove rm list ls path init scan install version help __complete -h --help -v --version
            command goto $argv
            return $status
    end

    set -l dir (command goto path $argv[1])
    set -l code $status
    if test $code -ne 0
        return $code
    end

    cd "$dir"
end
`

const powershellFunctionTemplate = `function %s {
    [CmdletBinding()]
    param(
        [Parameter(ValueFromRemainingArguments=$true)]
        [string[]]$GotoArgs
    )

    $gotoExe = @(Get-Command goto -CommandType Application -ErrorAction Stop)[0].Source

    if ($GotoArgs.Count -eq 0) {
        & $gotoExe @GotoArgs
        return
    }

    $reserved = @('add', 'remove', 'rm', 'list', 'ls', 'path', 'init', 'scan', 'install', 'version', 'help', '__complete', '-h', '--help', '-v', '--version')
    if ($reserved -ccontains $GotoArgs[0]) {
        & $gotoExe @GotoArgs
        return
    }

    $dir = & $gotoExe path $GotoArgs[0]
    $code = $LASTEXITCODE
    if ($code -ne 0) {
        return
    }

    Set-Location -LiteralPath $dir
}
`

const bashCompletion = `_goto_completion() {
  local cur
  cur="${COMP_WORDS[COMP_CWORD]}"
  COMPREPLY=()
  while IFS= read -r mark; do
    COMPREPLY+=("$mark")
  done < <(command goto __complete "$cur" 2>/dev/null)
}

complete -F _goto_completion goto
complete -F _goto_completion gt
`

const zshCompletion = `_goto() {
  local -a marks
  marks=("${(@f)$(command goto __complete "${words[CURRENT]}" 2>/dev/null)}")
  compadd -- "${marks[@]}"
}

compdef _goto goto gt
`

const fishCompletion = `complete -c goto -f -a "(command goto __complete)"
complete -c gt -f -a "(command goto __complete)"
`

const powershellCompletion = `function script:GotoCompletionMarks {
    param([string]$WordToComplete)

    $gotoCommand = Get-Command goto -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($null -eq $gotoCommand) {
        return
    }

    & $gotoCommand.Source __complete $WordToComplete 2>$null |
        Where-Object { -not [string]::IsNullOrWhiteSpace($_) } |
        ForEach-Object { [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_) }
}

# Completer for the goto/gt wrapper functions (their remaining-arguments parameter).
Register-ArgumentCompleter -CommandName goto,gt -ParameterName GotoArgs -ScriptBlock {
    param($commandName, $parameterName, $wordToComplete, $commandAst, $fakeBoundParameters)
    GotoCompletionMarks -WordToComplete $wordToComplete
}

# Completer for when goto/gt resolve directly to the native executable (no wrapper loaded).
Register-ArgumentCompleter -Native -CommandName goto,gt -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    GotoCompletionMarks -WordToComplete $wordToComplete
}
`

func scriptFromTemplate(template, completion string) string {
	return fmt.Sprintf(template, "goto") + "\n" + fmt.Sprintf(template, "gt") + "\n" + completion
}

// SupportedShells returns the shells for which integration is available.
func SupportedShells() []string {
	return append([]string(nil), supportedShells...)
}

// Script returns the shell integration snippet for the given shell.
func Script(shell string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(shell)) {
	case "bash":
		return scriptFromTemplate(posixFunctionTemplate, bashCompletion), nil
	case "zsh":
		return scriptFromTemplate(posixFunctionTemplate, zshCompletion), nil
	case "fish":
		return scriptFromTemplate(fishFunctionTemplate, fishCompletion), nil
	case "powershell", "pwsh", "posh":
		return scriptFromTemplate(powershellFunctionTemplate, powershellCompletion), nil
	default:
		return "", fmt.Errorf("unsupported shell %q (supported: %s)", shell, strings.Join(supportedShells, ", "))
	}
}
