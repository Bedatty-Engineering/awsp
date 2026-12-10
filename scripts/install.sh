#!/usr/bin/env bash
# Install awsp from a checkout or a versioned GitHub Release package.

set -euo pipefail

readonly repo='Bedatty-Engineering/awsp'
readonly archive_name='awsp.tar.gz'
install_dir="${AWSP_INSTALL_DIR:-${1:-$HOME/.local/bin}}"
data_dir="${AWSP_DATA_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/awsp}"
requested_version="${AWSP_VERSION:-latest}"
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

if [[ -n "$script_source" && -f "$script_source" ]]; then
  script_dir=$(cd "$(dirname "$script_source")" && pwd)
  repo_root="$script_dir/.."
fi

source_root=''
if [[ -f "$repo_root/awsp" && -f "$repo_root/shell/awsp.sh" ]]; then
  source_root="$repo_root"
else
  if [[ "$requested_version" != latest && ! "$requested_version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    printf 'awsp installer: AWSP_VERSION must be latest or a stable tag such as v1.2.3.\n' >&2
    exit 1
  fi
  command -v curl >/dev/null 2>&1 || {
    printf 'awsp installer: curl is required to download awsp.\n' >&2
    exit 1
  }
  command -v tar >/dev/null 2>&1 || {
    printf 'awsp installer: tar is required to extract the release package.\n' >&2
    exit 1
  }

  work_dir=$(mktemp -d "${TMPDIR:-/tmp}/awsp-install.XXXXXX")
  if [[ "$requested_version" == latest ]]; then
    download_base="https://github.com/$repo/releases/latest/download"
  else
    download_base="https://github.com/$repo/releases/download/$requested_version"
  fi
  curl -fsSL "$download_base/$archive_name" -o "$work_dir/$archive_name"
  curl -fsSL "$download_base/checksums.txt" -o "$work_dir/checksums.txt"

  expected_checksum=$(awk -v name="$archive_name" '$2 == name { print $1 }' "$work_dir/checksums.txt")
  if [[ ! "$expected_checksum" =~ ^[[:xdigit:]]{64}$ ]]; then
    printf 'awsp installer: release checksum for %s is missing or invalid.\n' "$archive_name" >&2
    exit 1
  fi
  if command -v sha256sum >/dev/null 2>&1; then
    actual_checksum=$(sha256sum "$work_dir/$archive_name" | awk '{ print $1 }')
  elif command -v shasum >/dev/null 2>&1; then
    actual_checksum=$(shasum -a 256 "$work_dir/$archive_name" | awk '{ print $1 }')
  else
    printf 'awsp installer: sha256sum or shasum is required to verify the release package.\n' >&2
    exit 1
  fi
  if [[ "$actual_checksum" != "$expected_checksum" ]]; then
    printf 'awsp installer: release package checksum does not match.\n' >&2
    exit 1
  fi

  mkdir "$work_dir/package"
  tar -xzf "$work_dir/$archive_name" -C "$work_dir/package"
  source_root="$work_dir/package"
fi

if [[ ! -s "$source_root/awsp" || ! -f "$source_root/shell/awsp.sh" ]]; then
  printf 'awsp installer: package is missing the command or shell integration.\n' >&2
  exit 1
fi
if ! head -n 1 "$source_root/awsp" | grep -q '^#!/usr/bin/env bash$'; then
  printf 'awsp installer: package command is not a valid awsp executable.\n' >&2
  exit 1
fi
bash -n "$source_root/awsp"
bash -n "$source_root/shell/awsp.sh"

mkdir -p "$install_dir" "$data_dir"
temporary_binary=$(mktemp "$install_dir/.awsp-install.XXXXXX")
temporary_integration=$(mktemp "$data_dir/.awsp-install.XXXXXX")
cp "$source_root/awsp" "$temporary_binary"
cp "$source_root/shell/awsp.sh" "$temporary_integration"
chmod 755 "$temporary_binary"
chmod 644 "$temporary_integration"
mv -f "$temporary_binary" "$install_dir/awsp"
temporary_binary=''
mv -f "$temporary_integration" "$data_dir/awsp.sh"
temporary_integration=''

printf 'Installed awsp to %s/awsp\n' "$install_dir"
printf 'Installed shell integration to %s/awsp.sh\n' "$data_dir"
case ":${PATH}:" in
  *":${install_dir}:"*) ;;
  *) printf 'Add this directory to PATH: %s\n' "$install_dir" ;;
esac
printf 'Add this line to ~/.bashrc or ~/.zshrc to enable shell profile switching:\n  source "%s/awsp.sh"\n' "$data_dir"
