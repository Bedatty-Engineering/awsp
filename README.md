<table>
<tr>
<td><img src="https://github.com/Bedatty-Engineering.png" alt="Bedatty Engineering" width="72" /></td>
<td><h1>awsp</h1><p>An AWS CLI profile switcher with interactive selection, SSO login, and shell integration.</p></td>
</tr>
</table>

[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Interactive picker](https://img.shields.io/badge/interactive-fzf-FFB000?logo=terminal&logoColor=white)](https://github.com/junegunn/fzf)
[![License](https://img.shields.io/badge/license-MIT-2ea44f)](./LICENSE)
[![AWS CLI](https://img.shields.io/badge/AWS-CLI%20v2-232F3E?logo=amazonaws&logoColor=white)](https://docs.aws.amazon.com/cli/)

`awsp` is a Go command line tool for managing configured
[AWS CLI](https://docs.aws.amazon.com/cli/) profiles. It supports profile
selection, SSO login/logout, credential status, and region environment
variables. Release binaries are available for macOS, Linux, and Windows; the
current-shell integrations support Bash, Zsh, and PowerShell.

## 🧭 How it works

```mermaid
flowchart LR
    User[👩‍💻 Developer] --> Picker[🧭 awsp menu or command]
    Picker --> Profile[⚙️ AWS CLI profile]
    Profile --> Check[🛡️ STS credential check]
    Check -->|Expired SSO session| Login[🔐 aws sso login]
    Check -->|Valid credentials| Shell[🖥️ Current shell]
    Login --> Shell
    Shell --> Env[🌎 AWS_PROFILE and region variables]
```

`awsp` reads existing profiles from AWS CLI configuration. Its shell integration
applies the selected profile and region to the current terminal. If an SSO
session has expired, `awsp` starts login for the selected profile.

## 📚 Contents

- [How it works](#-how-it-works)
- [Features](#-features)
- [Requirements](#-requirements)
- [Install](#-install)
- [Shell integration](#-shell-integration)
- [Update](#-update)
- [Usage](#-usage)
- [AI agents](#-ai-agents)
- [Build from source](#-build-from-source)
- [Profiles and SSO](#-profiles-and-sso)
- [Uninstall](#-uninstall)
- [Changelog](#-changelog)
- [Maintainer automation](#-maintainer-automation)
- [Privacy](#-privacy)
- [License](#-license)

## ✨ Features

- Select AWS profiles interactively with `fzf` or switch by name.
- Set `AWS_PROFILE`, `AWS_REGION`, and `AWS_DEFAULT_REGION` in the current shell.
- Check authentication through AWS STS.
- Start an SSO login for a profile or log out of all SSO sessions.
- Install, update, and uninstall the command independently of dotfiles.
- Run native binaries for macOS, Linux, and Windows with Bash, Zsh, and PowerShell current-shell integrations.
- Let MCP clients discover profiles and check authentication without exposing credential values.

## ✅ Requirements

| Dependency | Needed for |
| --- | --- |
| macOS, Linux, or Windows (amd64 or arm64) | Running a matching release binary |
| AWS CLI v2 | Profile commands and SSO |
| [fzf](https://github.com/junegunn/fzf) | Interactive profile picker |
| Bash 3.2+ or Zsh | Current-shell integration on macOS/Linux |
| PowerShell | Current-shell integration on Windows |
| `curl`, `tar`, and `sha256sum` or `shasum` | Install and update from a release on macOS/Linux |

## 📦 Install

Install the latest version directly:

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/awsp/main/scripts/install.sh | bash
```

Pin an exact stable release when you need a reproducible install:

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/awsp/main/scripts/install.sh | AWSP_VERSION=v1.2.3 bash
```

The installer downloads the matching macOS or Linux release archive and
verifies it against `checksums.txt` before installing the command and Bash/Zsh
integration. Release archives are published for macOS, Linux, and Windows on
amd64 and arm64. Browse available versions in
[GitHub Releases](https://github.com/Bedatty-Engineering/awsp/releases). On
Windows, the installer is manual: extract the matching ZIP archive and add its
directory to `PATH`. The ZIP contains `awsp.exe`; download the PowerShell
wrapper from the same release tag into that directory:

```powershell
$installDir = 'C:\tools\awsp' # Directory containing awsp.exe
$version = 'v0.2.0'            # Match the release ZIP you downloaded
Invoke-WebRequest "https://raw.githubusercontent.com/Bedatty-Engineering/awsp/$version/shell/awsp.ps1" -OutFile (Join-Path $installDir 'awsp.ps1')
. (Join-Path $installDir 'awsp.ps1')
```

The macOS/Linux installer places `awsp` in `~/.local/bin` and the Bash/Zsh
integration in `~/.local/share/awsp`. If needed, set custom directories:

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/awsp/main/scripts/install.sh | AWSP_INSTALL_DIR="$HOME/bin" AWSP_DATA_DIR="$HOME/.local/share/awsp" bash
```

You can also clone the repository and install from the checkout:

```sh
git clone https://github.com/Bedatty-Engineering/awsp.git
cd awsp
./scripts/install.sh
```

## 🐚 Shell integration

A standalone process cannot change environment variables in its parent shell.
The Bash/Zsh integration forwards state-changing commands to `awsp` and applies
its output to the current shell. Add this line to `~/.zshrc` or `~/.bashrc`
after ensuring `~/.local/bin` is on `PATH`:

```sh
source "$HOME/.local/share/awsp/awsp.sh"
```

Then restart the shell or source the file once. `awsp use`, the interactive
picker, `awsp clear`, and `awsp logout` will update the current terminal.

On Windows, add the extracted release directory to `PATH`, then dot-source
`awsp.ps1` from your PowerShell profile:

```powershell
. "$HOME\path\to\awsp.ps1"
```

Without the integration, evaluate the shell commands printed by the executable:

```sh
eval "$(awsp use my-profile)"
eval "$(awsp)"  # interactive selection
```

## 🔄 Update

Update both the executable and shell integration from a checkout:

```sh
./scripts/update.sh
```

Or run the updater from GitHub:

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/awsp/main/scripts/update.sh | bash
```

Set `AWSP_VERSION=v1.2.3` before `bash` to update to a specific release instead
of the latest stable version.

On Windows PowerShell, update the existing binary and wrapper directly from
GitHub:

```powershell
irm https://raw.githubusercontent.com/Bedatty-Engineering/awsp/main/scripts/update.ps1 | iex
```

Set `$env:AWSP_VERSION = 'v0.2.0'` before running the command to pin a stable
release. The updater finds `awsp.exe` on `PATH` or uses `AWSP_INSTALL_DIR`,
verifies the archive checksum, and refreshes `awsp.exe` plus `awsp.ps1`.
Close any running `awsp` process before updating. On macOS/Linux, the updater
requires an existing installation and verifies the release checksum before
replacing the command and shell integration. Set `AWSP_INSTALL_DIR` or
`AWSP_DATA_DIR` when using custom locations.

## 🛠️ Build from source

```sh
make build
```

This writes `dist/awsp`. To build and install from a checkout, run
`make install`; Go must be installed. The release workflow builds and packages
the macOS, Linux, and Windows binaries.

## 🚀 Usage

```sh
awsp                          # Choose a profile with fzf
awsp use <profile>            # Switch profiles
awsp list                     # List configured profiles
awsp status                   # Show profile and STS authentication status
awsp login [profile]          # Start SSO login (defaults to AWS_PROFILE)
awsp logout                   # Log out of all AWS SSO sessions
awsp clear                    # Clear profile and region variables
awsp mcp                      # Start the read-only MCP server for agents
awsp help                     # Show command help
```

## 🤖 AI agents

`awsp mcp` exposes `awsp.profiles.list`, `awsp.profile.status`, and
`awsp.profile.prepare` over stdio. These tools return profile names, regions,
SSO configuration status, authentication status, and non-secret environment
values. The server cannot change the environment of its MCP client.

Register the server with Codex:

```sh
codex mcp add awsp -- awsp mcp
```

Register it with Claude Code:

```sh
claude mcp add --transport stdio --scope user awsp -- awsp mcp
```

The SSO login tool is opt-in because it updates the local AWS SSO cache and may
open a browser. Add `--allow-auth` to the server command to expose
`awsp.profile.login`.

## ☁️ Profiles and SSO

`awsp` reads profiles from the AWS CLI configuration in `~/.aws/config` and
credentials files. It does not create or edit AWS credentials. Configure
profiles with `aws configure`, `aws configure sso`, or your existing
configuration management.

Switching profiles checks AWS STS. If the selected profile uses SSO and its
session is missing or expired, `awsp` starts `aws sso login` for that profile.
The region from the profile is exported as both `AWS_REGION` and
`AWS_DEFAULT_REGION`. Switching to a profile without a configured region clears
those variables to avoid retaining the previous profile's region.

## 🗑️ Uninstall

On macOS and Linux, remove the command and shell integration directly:

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/awsp/main/scripts/uninstall.sh | bash
```

If you installed from a checkout, you can also run `./scripts/uninstall.sh`.
On Windows, remove `awsp.exe` and `awsp.ps1` from the directory where you
extracted the release ZIP with PowerShell:

```powershell
$awsp = Get-Command awsp.exe -ErrorAction Stop
$installDir = Split-Path $awsp.Source
Remove-Item -Force (Join-Path $installDir 'awsp.exe'), (Join-Path $installDir 'awsp.ps1')
```

Remove the `source` or dot-source line from your shell profile as well. The
uninstaller does not delete AWS configuration, credentials, or SSO cache data.

If you installed into custom directories, pass them to the macOS/Linux
uninstaller with environment variables:

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/awsp/main/scripts/uninstall.sh | AWSP_INSTALL_DIR="$HOME/bin" AWSP_DATA_DIR="$HOME/.local/share/awsp" bash
```

## 📝 Changelog

See [CHANGELOG.md](CHANGELOG.md) for stable release notes. It is updated automatically when a stable GitHub Release is published.

## ⚙️ Maintainer automation

Shared workflows in
[`modules-hub`](https://github.com/Bedatty-Engineering/modules-hub) validate
pull requests, approve allowlisted authors as `bedatty-bot`, sync labels, and
run weekly maintenance. Stale PRs and issues close 7 days after receiving the
stale label. Manual maintenance runs preview changes by default.

Conventional commits merged into `main` create stable GitHub Releases with
macOS, Linux, and Windows archives plus `checksums.txt`. Publishing a stable
release updates the changelog. The manual backmerge uses `main → dev` only when
the `dev` branch exists.

If a release was published but its changelog update failed, rerun only the
changelog update with the existing tag:

```sh
gh workflow run release.yml --repo Bedatty-Engineering/awsp --ref main \
  --field dry_run=true --field changelog_release_tag=v0.4.0
```

This does not publish another binary release.

## 🔒 Privacy

The repository contains no account names, AWS account identifiers,
credentials, or machine-specific paths. AWS configuration and credential files
remain under the user's control and are not modified by the installer.

## 📄 License

MIT. See [LICENSE](LICENSE).

---

<p align="center">
  <a href="https://github.com/Bedatty-Engineering"><strong>Bedatty Engineering</strong></a> — personal projects and experiments<br />
  <sub>Thank you for stopping by.</sub>
</p>
