param(
    [string]$Version = ""
)

$ErrorActionPreference = "Stop"

if (-not $Version) {
    try {
        $Version = (git describe --tags --always --dirty 2>$null).Trim()
    } catch {
        $Version = "dev"
    }
    if (-not $Version) { $Version = "dev" }
}

$dist = Join-Path $PSScriptRoot "..\dist"
New-Item -ItemType Directory -Force -Path $dist | Out-Null

$targets = @(
    @{ GOOS = "linux";   GOARCH = "amd64"; Out = "ViSeen-linux-amd64" },
    @{ GOOS = "linux";   GOARCH = "arm64"; Out = "ViSeen-linux-arm64" },
    @{ GOOS = "darwin";  GOARCH = "amd64"; Out = "ViSeen-darwin-amd64" },
    @{ GOOS = "darwin";  GOARCH = "arm64"; Out = "ViSeen-darwin-arm64" },
    @{ GOOS = "windows"; GOARCH = "amd64"; Out = "ViSeen-windows-amd64.exe" }
)

$ldflags = "-s -w -X main.version=$Version"
$checksumLines = @()

foreach ($t in $targets) {
    $env:CGO_ENABLED = "0"
    $env:GOOS = $t.GOOS
    $env:GOARCH = $t.GOARCH
    $outPath = Join-Path $dist $t.Out
    Write-Host "Building $($t.Out)..."
    go build -trimpath -ldflags="$ldflags" -o $outPath ./cmd/ViSeen
    if ($LASTEXITCODE -ne 0) { throw "Build failed for $($t.Out)" }

    $hash = (Get-FileHash -Algorithm SHA256 -Path $outPath).Hash.ToLower()
    $sizeMB = [math]::Round((Get-Item $outPath).Length / 1MB, 2)
    Write-Host "  -> $sizeMB MB  sha256:$hash"
    $checksumLines += "$hash  $($t.Out)"
}

Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
Set-Content -Path (Join-Path $dist "checksums.txt") -Value ($checksumLines -join "`n") -Encoding ascii
Write-Host "Done! Artifacts written to $dist"
