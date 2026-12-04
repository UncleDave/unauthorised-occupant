param(
    [ValidatePattern('^[0-9]+\.[0-9]+\.[0-9]+$')]
    [string]$Version = '0.8.0',
    [ValidatePattern('^[a-fA-F0-9]{64}$')]
    [string]$ReleasePublicKey
)
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    $flags = "-H=windowsgui -s -w -X unauthorised-occupant/internal/releasefeed.ClientVersion=$Version"
    if ($ReleasePublicKey) {
        $flags += " -X unauthorised-occupant/internal/releasefeed.PinnedPublicKey=$ReleasePublicKey"
    }
    go build -buildvcs=false -trimpath "-ldflags=$flags" -o Occupant.exe .
    if ($LASTEXITCODE -ne 0) { throw 'Occupant build failed.' }
    go build -buildvcs=false -trimpath "-ldflags=$flags" -o Occupant-updater.exe ./cmd/occupant-updater
    if ($LASTEXITCODE -ne 0) { throw 'Occupant updater companion build failed.' }
    Get-FileHash Occupant.exe, Occupant-updater.exe -Algorithm SHA256
}
finally { Pop-Location }
