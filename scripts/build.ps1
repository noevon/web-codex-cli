param([switch]$Test)

$ErrorActionPreference = 'Stop'
if ($Test) {
    & (Join-Path $PSScriptRoot 'test.ps1')
}

Push-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
try {
    go build -buildvcs=false -trimpath -ldflags='-s -w' -o wezremote.exe .
    if ($LASTEXITCODE -ne 0) { throw 'Build failed.' }
    Write-Output (Resolve-Path -LiteralPath .\wezremote.exe).Path
}
finally {
    Pop-Location
}
