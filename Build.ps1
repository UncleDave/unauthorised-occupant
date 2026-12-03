$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    go build -buildvcs=false -trimpath '-ldflags=-H=windowsgui -s -w' -o Occupant.exe .
    if ($LASTEXITCODE -ne 0) { throw 'Occupant build failed.' }
    Get-FileHash Occupant.exe -Algorithm SHA256
}
finally { Pop-Location }
