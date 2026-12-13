#!/usr/bin/env bash
# Remove awsp and its shell integration.

set -euo pipefail

install_dir="${AWSP_INSTALL_DIR:-${1:-$HOME/.local/bin}}"
data_dir="${AWSP_DATA_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/awsp}"
target="$install_dir/awsp"
integration_target="$data_dir/awsp.sh"

if [[ -x "$target" ]]; then
  "$target" agent remove || printf 'Could not remove awsp MCP settings automatically; remove the awsp server from Codex/Claude manually.\n' >&2
fi

if [[ -f "$target" || -L "$target" ]]; then
  rm -f "$target"
  printf 'Removed %s\n' "$target"
else
  printf 'awsp is not installed at %s\n' "$target"
fi

if [[ -f "$integration_target" || -L "$integration_target" ]]; then
  rm -f "$integration_target"
  printf 'Removed %s\n' "$integration_target"
else
  printf 'Shell integration is not installed at %s\n' "$integration_target"
fi

rc_file=''
case "${SHELL##*/}" in
  zsh) rc_file="$HOME/.zshrc" ;;
  bash)
    if [[ "$(uname -s)" == Darwin ]]; then rc_file="$HOME/.bash_profile"; else rc_file="$HOME/.bashrc"; fi
    ;;
esac
if [[ -n "$rc_file" && -f "$rc_file" ]]; then
  source_line="source \"$data_dir/awsp.sh\""
  path_line="export PATH=\"$install_dir:\$PATH\""
  if grep -Fqx "$source_line" "$rc_file" || grep -Fqx "$path_line" "$rc_file"; then
    temporary_rc=$(mktemp "${rc_file}.tmp.XXXXXX")
    grep -Fvx -e "$source_line" -e "$path_line" "$rc_file" > "$temporary_rc" || true
    cat "$temporary_rc" > "$rc_file"
    rm -f "$temporary_rc"
    printf 'Removed awsp setup lines from %s\n' "$rc_file"
  fi
fi
