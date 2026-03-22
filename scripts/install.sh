#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

go build -o baish ./cmd/baish

if [[ ! -d "$HOME/.local/bin" ]]; then
  mkdir -p "$HOME/.local/bin"
fi

install_path="$HOME/.local/bin/baish"
cp ./baish "$install_path"

echo "Installed baish to $install_path"

shell_name="$(basename "${SHELL:-}")"
case "$shell_name" in
  zsh)
    rc_file="$HOME/.zshrc"
    init_cmd="eval \"\$($install_path init zsh)\""
    ;;
  *)
    rc_file="$HOME/.bashrc"
    init_cmd="eval \"\$($install_path init bash)\""
    ;;
esac

touch "$rc_file"

legacy_bash='eval "$(baish init bash)"'
legacy_zsh='eval "$(baish init zsh)"'
tmp_file="$(mktemp)"
grep -Fvx "$legacy_bash" "$rc_file" | grep -Fvx "$legacy_zsh" > "$tmp_file" || true
mv "$tmp_file" "$rc_file"

if grep -Fqx "$init_cmd" "$rc_file"; then
  echo "bAIsh init already exists in $rc_file"
else
  printf "\n%s\n" "$init_cmd" >> "$rc_file"
  echo "Added bAIsh init to $rc_file"
fi

echo "Restart your shell or run: source $rc_file"
