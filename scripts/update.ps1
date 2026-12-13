# Update awsp from the latest or a pinned stable Windows GitHub Release.
$ErrorActionPreference = 'Stop'
$repo = 'Bedatty-Engineering/awsp'
$requestedVersion = if ($env:AWSP_VERSION) { $env:AWSP_VERSION } else { 'latest' }
if ($requestedVersion -ne 'latest' -and $requestedVersion -notmatch '^v\d+\.\d+\.\d+$') {
    throw 'AWSP_VERSION must be latest or a stable tag such as v1.2.3.'
}

$installedCommand = Get-Command awsp.exe -ErrorAction SilentlyContinue
$installDir = if ($env:AWSP_INSTALL_DIR) {
    $env:AWSP_INSTALL_DIR
} elseif ($installedCommand) {
    Split-Path $installedCommand.Source
} else {
    throw 'awsp.exe was not found on PATH; set AWSP_INSTALL_DIR to its directory.'
}
$target = Join-Path $installDir 'awsp.exe'
if (-not (Test-Path $target)) { throw "awsp is not installed at $target." }

$architecture = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
$arch = switch ($architecture.ToUpperInvariant()) {
    'AMD64' { 'amd64' }
    'ARM64' { 'arm64' }
    default { throw "Unsupported Windows architecture: $architecture" }
}
$releaseTag = if ($requestedVersion -eq 'latest') {
    (Invoke-RestMethod "https://api.github.com/repos/$repo/releases/latest").tag_name
} else {
    $requestedVersion
}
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
    $newBinary = Join-Path $package 'awsp.exe'
    if (-not (Test-Path $newBinary)) { throw 'Release archive does not contain awsp.exe.' }
    $newWrapper = Join-Path $temp 'awsp.ps1'
    Invoke-WebRequest -Uri "https://raw.githubusercontent.com/$repo/$releaseTag/shell/awsp.ps1" -OutFile $newWrapper

    $temporaryBinary = Join-Path $installDir '.awsp-update.exe'
    $temporaryWrapper = Join-Path $installDir '.awsp-update.ps1'
    Copy-Item $newBinary $temporaryBinary -Force
    Copy-Item $newWrapper $temporaryWrapper -Force
    Move-Item $temporaryBinary $target -Force
    Move-Item $temporaryWrapper (Join-Path $installDir 'awsp.ps1') -Force
    Write-Host "Updated awsp to $releaseTag in $installDir"
    $agents = @('codex', 'claude') | Where-Object { Get-Command $_ -ErrorAction SilentlyContinue }
    if ($agents.Count -gt 0) {
        & $target agent setup
        if ($LASTEXITCODE -ne 0) { throw 'awsp agent setup failed.' }
    }
    Write-Host 'Restart the terminal and agent client to load awsp.'
} finally {
    Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item (Join-Path $installDir '.awsp-update.exe'), (Join-Path $installDir '.awsp-update.ps1') -Force -ErrorAction SilentlyContinue
}
