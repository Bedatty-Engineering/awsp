#!/usr/bin/env bash
# Update awsp from a checkout or a versioned GitHub Release package.

set -euo pipefail

install_dir="${AWSP_INSTALL_DIR:-${1:-$HOME/.local/bin}}"
data_dir="${AWSP_DATA_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/awsp}"
if [[ ! -x "$install_dir/awsp" ]]; then
  printf 'awsp updater: no executable found at %s/awsp\n' "$install_dir" >&2
  printf 'Install awsp first with scripts/install.sh.\n' >&2
  exit 1
fi

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
if [[ -f "$script_dir/install.sh" ]]; then
  AWSP_INSTALL_DIR="$install_dir" AWSP_DATA_DIR="$data_dir" \
    "$script_dir/install.sh"
else
  curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/awsp/main/scripts/install.sh |
    AWSP_INSTALL_DIR="$install_dir" AWSP_DATA_DIR="$data_dir" bash
fi
