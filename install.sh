#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$script_dir"

if ! command -v go >/dev/null 2>&1; then
  echo "Error: go was not found on PATH. Install Go, then rerun this script." >&2
  exit 1
fi

install_dir="${GOTO_INSTALL_DIR:-$HOME/.local/bin}"
binary_name="goto"
alias_name="gt"
install_path="$install_dir/$binary_name"
alias_path="$install_dir/$alias_name"

echo "Building $binary_name..."
go build -o "$binary_name" .

echo "Installing to $install_path and $alias_path..."
mkdir -p "$install_dir"
cp "$binary_name" "$install_path"
cp "$binary_name" "$alias_path"
chmod +x "$install_path" "$alias_path"

echo
echo "Installed $binary_name to $install_path"
echo "Installed $alias_name to $alias_path as a short alias for $binary_name"

case ":${PATH:-}:" in
  *":$install_dir:"*)
    ;;
  *)
    echo
    echo "Note: $install_dir is not on your PATH."
    echo "Add it to PATH so your shell can find '$binary_name' and '$alias_name'."
    ;;
esac

shell_name="$(basename "${SHELL:-}")"
echo
echo "Next: enable persistent shell integration and completion so 'goto <name>' and 'gt <name>' can change directories."
case "$shell_name" in
  bash)
    echo 'Run:'
    echo '  goto install bash'
    ;;
  zsh)
    echo 'Run:'
    echo '  goto install zsh'
    ;;
  fish)
    echo 'Run:'
    echo '  goto install fish'
    ;;
  *)
    echo 'Run the install command for your shell, for example:'
    echo '  ./goto install "$(basename "$SHELL")"'
    echo '  goto install bash'
    echo '  goto install zsh'
    echo '  goto install fish'
    ;;
esac
echo "Open a new shell, or reload your startup file, after running it."
