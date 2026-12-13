# Install awsp and configure its PowerShell and agent integrations.
$ErrorActionPreference = 'Stop'
$repo = 'Bedatty-Engineering/awsp'
$requestedVersion = if ($env:AWSP_VERSION) { $env:AWSP_VERSION } else { 'latest' }
$installDir = if ($env:AWSP_INSTALL_DIR) { $env:AWSP_INSTALL_DIR } else { Join-Path $HOME '.local/bin' }
if ($requestedVersion -ne 'latest' -and $requestedVersion -notmatch '^v\d+\.\d+\.\d+$') {
    throw 'AWSP_VERSION must be latest or a stable tag such as v1.2.3.'
}
$architecture = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
$arch = switch ($architecture.ToUpperInvariant()) {
    'AMD64' { 'amd64' }
    'ARM64' { 'arm64' }
    default { throw "Unsupported Windows architecture: $architecture" }
}
$releaseTag = if ($requestedVersion -eq 'latest') {
    (Invoke-RestMethod "https://api.github.com/repos/$repo/releases/latest").tag_name
} else { $requestedVersion }
$asset = "awsp_windows_$arch.zip"
$base = "https://github.com/$repo/releases/download/$releaseTag"
$temp = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $temp | Out-Null
try {
    $archive = Join-Path $temp $asset
    Invoke-WebRequest -Uri "$base/$asset" -OutFile $archive
    Invoke-WebRequest -Uri "$base/checksums.txt" -OutFile (Join-Path $temp 'checksums.txt')
    $line = Get-Content (Join-Path $temp 'checksums.txt') | Where-Object { $_ -match "\s+$([regex]::Escape($asset))$" } | Select-Object -First 1
    if (-not $line) { throw "Checksum for $asset is missing." }
    $expected = ($line -split '\s+')[0].ToLowerInvariant()
    $actual = (Get-FileHash $archive -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $expected) { throw "Checksum verification failed for $asset." }

    $package = Join-Path $temp 'package'
    Expand-Archive -Path $archive -DestinationPath $package
    $binary = Join-Path $package 'awsp.exe'
    if (-not (Test-Path $binary)) { throw 'Release archive does not contain awsp.exe.' }
    $wrapper = Join-Path $temp 'awsp.ps1'
    Invoke-WebRequest -Uri "https://raw.githubusercontent.com/$repo/$releaseTag/shell/awsp.ps1" -OutFile $wrapper
    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
    Copy-Item $binary (Join-Path $installDir 'awsp.exe') -Force
    Copy-Item $wrapper (Join-Path $installDir 'awsp.ps1') -Force

    $profileDirectory = Split-Path -Parent $PROFILE
    New-Item -ItemType Directory -Path $profileDirectory -Force | Out-Null
    if (-not (Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE | Out-Null }
    $wrapperPath = Join-Path $installDir 'awsp.ps1'
    $profileLine = ". `"$wrapperPath`""
    if (-not (Select-String -Path $PROFILE -SimpleMatch -Quiet -Pattern $profileLine)) {
        Add-Content -Path $PROFILE -Value $profileLine
    }
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (($userPath -split ';') -notcontains $installDir) {
        [Environment]::SetEnvironmentVariable('Path', (@($userPath, $installDir) -join ';').Trim(';'), 'User')
    }
    if (($env:PATH -split ';') -notcontains $installDir) { $env:PATH = "$installDir;$env:PATH" }

    $agents = @('codex', 'claude') | Where-Object { Get-Command $_ -ErrorAction SilentlyContinue }
    if ($agents.Count -gt 0) {
        & (Join-Path $installDir 'awsp.exe') agent setup
        if ($LASTEXITCODE -ne 0) { throw 'awsp agent setup failed.' }
    } else {
        Write-Host "No Codex or Claude Code CLI found. Install one, then run: `"$(Join-Path $installDir 'awsp.exe')`" agent setup"
    }
    Write-Host "Installed awsp $releaseTag in $installDir and configured $PROFILE"
    Write-Host 'Restart the terminal and agent client to load awsp.'
} finally {
    Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue
}
