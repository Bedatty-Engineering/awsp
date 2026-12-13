# Remove awsp's Windows command, shell wrapper, and agent registrations.
$ErrorActionPreference = 'Stop'
$installDir = if ($env:AWSP_INSTALL_DIR) { $env:AWSP_INSTALL_DIR } else { Join-Path $HOME '.local/bin' }
$binary = Join-Path $installDir 'awsp.exe'
if (Test-Path $binary) {
    & $binary agent remove
    if ($LASTEXITCODE -ne 0) { Write-Warning 'Could not remove awsp MCP settings; remove the awsp server from Codex/Claude manually.' }
}
$wrapperPath = Join-Path $installDir 'awsp.ps1'
$profileLine = ". `"$wrapperPath`""
if (Test-Path $PROFILE) {
    $remaining = Get-Content $PROFILE | Where-Object { $_ -ne $profileLine }
    Set-Content -Path $PROFILE -Value $remaining
}
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
$filteredPath = @($userPath -split ';' | Where-Object { $_ -and $_ -ne $installDir })
[Environment]::SetEnvironmentVariable('Path', ($filteredPath -join ';'), 'User')
foreach ($file in @('awsp.exe', 'awsp.ps1')) {
    $target = Join-Path $installDir $file
    if (Test-Path $target) { Remove-Item $target -Force; Write-Host "Removed $target" }
    else { Write-Host "Not installed: $target" }
}
