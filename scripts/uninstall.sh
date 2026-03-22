#!/usr/bin/env bash
set -euo pipefail

install_path="$HOME/.local/bin/baish"

cleanup_rc() {
  local rc_file="$1"
  [[ -f "$rc_file" ]] || return 0

  local tmp_file
  tmp_file="$(mktemp)"

  grep -Fvx 'eval "$(baish init bash)"' "$rc_file" \
    | grep -Fvx 'eval "$(baish init zsh)"' \
    | grep -Fvx "eval \"\$($install_path init bash)\"" \
    | grep -Fvx "eval \"\$($install_path init zsh)\"" \
    > "$tmp_file" || true

  mv "$tmp_file" "$rc_file"
  echo "Cleaned bAIsh init lines from $rc_file"
}

if [[ -f "$install_path" ]]; then
  rm -f "$install_path"
  echo "Removed $install_path"
else
  echo "No binary found at $install_path"
fi

cleanup_rc "$HOME/.bashrc"
cleanup_rc "$HOME/.zshrc"

echo "bAIsh uninstall complete"
