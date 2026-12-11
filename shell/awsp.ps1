# Dot-source this file from your PowerShell profile to let awsp update the
# current session. The awsp.exe binary must be available on PATH.

function awsp {
    $executable = Get-Command awsp.exe -ErrorAction Stop
    $action = if ($args.Count -gt 0) { $args[0] } else { 'select' }

    if ($action -in @('select', 'use', 'clear', 'logout')) {
        $updates = & $executable.Source --shell-output=powershell @args
        if ($LASTEXITCODE -ne 0) {
            return
        }
        if ($updates) {
            Invoke-Expression ($updates -join [Environment]::NewLine)
        }
        return
    }

    & $executable.Source @args
    return $LASTEXITCODE
}
