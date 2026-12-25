$ErrorActionPreference = 'Stop'

Push-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
try {
    $unformatted = gofmt -l main.go internal web
    if ($LASTEXITCODE -ne 0) { throw 'gofmt failed.' }
    if ($unformatted) { throw "Run gofmt -w on: $($unformatted -join ', ')" }

    go vet ./...
    if ($LASTEXITCODE -ne 0) { throw 'go vet failed.' }

    go test -p 1 ./...
    if ($LASTEXITCODE -ne 0) { throw 'Go tests failed.' }

    foreach ($file in Get-ChildItem -LiteralPath web/js -Filter '*.mjs' -File) {
        node --check $file.FullName
        if ($LASTEXITCODE -ne 0) { throw "Invalid JavaScript in $($file.Name)" }
    }
    $tests = Get-ChildItem -LiteralPath tests -Filter '*.test.mjs' -File
    node --test $tests.FullName
    if ($LASTEXITCODE -ne 0) { throw 'Browser module tests failed.' }
}
finally {
    Pop-Location
}
