#!/usr/bin/env bash
# Update awsp from a checkout or a versioned GitHub Release package.

set -euo pipefail

readonly repo='Bedatty-Engineering/awsp'
readonly archive_name='awsp.tar.gz'
install_dir="${AWSP_INSTALL_DIR:-${1:-$HOME/.local/bin}}"
data_dir="${AWSP_DATA_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/awsp}"
requested_version="${AWSP_VERSION:-latest}"
target="$install_dir/awsp"
integration_target="$data_dir/awsp.sh"
script_source="${BASH_SOURCE[0]:-}"
repo_root=''
work_dir=''
temporary_binary=''
temporary_integration=''

cleanup() {
  [[ -z "$temporary_binary" ]] || rm -f "$temporary_binary"
  [[ -z "$temporary_integration" ]] || rm -f "$temporary_integration"
  [[ -z "$work_dir" ]] || rm -rf "$work_dir"
}
trap cleanup EXIT

if [[ ! -x "$target" ]]; then
  printf 'awsp updater: no executable found at %s\n' "$target" >&2
  printf 'Install awsp first with scripts/install.sh.\n' >&2
  exit 1
fi

if [[ -n "$script_source" && -f "$script_source" ]]; then
  script_dir=$(cd "$(dirname "$script_source")" && pwd)
  repo_root="$script_dir/.."
fi

source_root=''
if [[ -f "$repo_root/awsp" && -f "$repo_root/shell/awsp.sh" ]]; then
  source_root="$repo_root"
else
  if [[ "$requested_version" != latest && ! "$requested_version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    printf 'awsp updater: AWSP_VERSION must be latest or a stable tag such as v1.2.3.\n' >&2
    exit 1
  fi
  command -v curl >/dev/null 2>&1 || {
    printf 'awsp updater: curl is required to download awsp.\n' >&2
    exit 1
  }
  command -v tar >/dev/null 2>&1 || {
    printf 'awsp updater: tar is required to extract the release package.\n' >&2
    exit 1
  }

  work_dir=$(mktemp -d "${TMPDIR:-/tmp}/awsp-update.XXXXXX")
  if [[ "$requested_version" == latest ]]; then
    download_base="https://github.com/$repo/releases/latest/download"
  else
    download_base="https://github.com/$repo/releases/download/$requested_version"
  fi
  curl -fsSL "$download_base/$archive_name" -o "$work_dir/$archive_name"
  curl -fsSL "$download_base/checksums.txt" -o "$work_dir/checksums.txt"

  expected_checksum=$(awk -v name="$archive_name" '$2 == name { print $1 }' "$work_dir/checksums.txt")
  if [[ ! "$expected_checksum" =~ ^[[:xdigit:]]{64}$ ]]; then
    printf 'awsp updater: release checksum for %s is missing or invalid.\n' "$archive_name" >&2
    exit 1
  fi
  if command -v sha256sum >/dev/null 2>&1; then
    actual_checksum=$(sha256sum "$work_dir/$archive_name" | awk '{ print $1 }')
  elif command -v shasum >/dev/null 2>&1; then
    actual_checksum=$(shasum -a 256 "$work_dir/$archive_name" | awk '{ print $1 }')
  else
    printf 'awsp updater: sha256sum or shasum is required to verify the release package.\n' >&2
    exit 1
  fi
  if [[ "$actual_checksum" != "$expected_checksum" ]]; then
    printf 'awsp updater: release package checksum does not match.\n' >&2
    exit 1
  fi

  mkdir "$work_dir/package"
  tar -xzf "$work_dir/$archive_name" -C "$work_dir/package"
  source_root="$work_dir/package"
fi

if [[ ! -s "$source_root/awsp" || ! -f "$source_root/shell/awsp.sh" ]]; then
  printf 'awsp updater: package is missing the command or shell integration.\n' >&2
  exit 1
fi
if ! head -n 1 "$source_root/awsp" | grep -q '^#!/usr/bin/env bash$'; then
  printf 'awsp updater: package command is not a valid awsp executable.\n' >&2
  exit 1
fi
bash -n "$source_root/awsp"
bash -n "$source_root/shell/awsp.sh"

mkdir -p "$install_dir" "$data_dir"
temporary_binary=$(mktemp "$install_dir/.awsp-update.XXXXXX")
temporary_integration=$(mktemp "$data_dir/.awsp-update.XXXXXX")
cp "$source_root/awsp" "$temporary_binary"
cp "$source_root/shell/awsp.sh" "$temporary_integration"

if cmp -s "$target" "$temporary_binary"; then
  printf 'awsp command is already up to date.\n'
  rm -f "$temporary_binary"
  temporary_binary=''
else
  chmod 755 "$temporary_binary"
  mv -f "$temporary_binary" "$target"
  temporary_binary=''
  printf 'Updated awsp at %s\n' "$target"
fi

if [[ -f "$integration_target" ]] && cmp -s "$integration_target" "$temporary_integration"; then
  printf 'Shell integration is already up to date.\n'
  rm -f "$temporary_integration"
  temporary_integration=''
else
  chmod 644 "$temporary_integration"
  mv -f "$temporary_integration" "$integration_target"
  temporary_integration=''
  printf 'Updated shell integration at %s\n' "$integration_target"
fi
