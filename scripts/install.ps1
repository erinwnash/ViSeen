$ErrorActionPreference = "Stop"

$Repo = if ($env:EYESAFE_REPO) { $env:EYESAFE_REPO } else { "erinwnash/ViSeen" }
$Version = if ($env:EYESAFE_VERSION) { $env:EYESAFE_VERSION } else { "latest" }
$InstallDir = if ($env:EYESAFE_INSTALL_DIR) { $env:EYESAFE_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "eyesafe\bin" }

$Asset = "eyesafe-windows-amd64.exe"
$BaseUrl = if ($Version -eq "latest") {
    "https://github.com/$Repo/releases/latest/download"
} else {
    "https://github.com/$Repo/releases/download/$Version"
}

$TmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("eyesafe-install-" + [System.Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $TmpDir | Out-Null
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

try {
    $BinTmp = Join-Path $TmpDir $Asset
    $SumTmp = Join-Path $TmpDir "checksums.txt"

    $downloaded = $false
    try {
        Write-Host "Downloading $Asset from $Repo ($Version)..."
        Invoke-WebRequest -UseBasicParsing -Uri "$BaseUrl/$Asset" -OutFile $BinTmp
        Invoke-WebRequest -UseBasicParsing -Uri "$BaseUrl/checksums.txt" -OutFile $SumTmp
        $downloaded = $true
    } catch {
        $downloaded = $false
    }

    if ($downloaded) {
        $expectedLine = Get-Content $SumTmp | Where-Object { $_ -match "\s+$([regex]::Escape($Asset))$" } | Select-Object -First 1
        if (-not $expectedLine) { throw "Checksum entry not found for $Asset" }
        $expected = ($expectedLine -split "\s+")[0].ToLower()
        $actual = (Get-FileHash -Algorithm SHA256 -Path $BinTmp).Hash.ToLower()
        if ($actual -ne $expected) {
            throw "SHA256 checksum mismatch! Expected $expected, got $actual"
        }
        Copy-Item -Force $BinTmp (Join-Path $InstallDir "eyesafe.exe")
        Write-Host "Installed eyesafe.exe to $InstallDir (SHA256 verified)"
    } elseif (Get-Command go -ErrorAction SilentlyContinue) {
        Write-Host "Release binary unavailable; building via go install..."
        $env:GOBIN = $InstallDir
        $env:CGO_ENABLED = "0"
        go install -trimpath -ldflags="-s -w" "github.com/$Repo/cmd/eyesafe@latest"
        if ($LASTEXITCODE -ne 0) { throw "go install failed" }
        Write-Host "Installed eyesafe.exe to $InstallDir"
    } else {
        throw "Failed to download release binary and Go is not installed."
    }

    # Add to User PATH idempotently
    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $segments = @()
    if ($userPath) { $segments = $userPath -split ";" | Where-Object { $_ -ne "" } }
    if ($segments -notcontains $InstallDir) {
        $newPath = ($segments + $InstallDir) -join ";"
        [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
        $env:Path = "$env:Path;$InstallDir"
        Write-Host "Added $InstallDir to your user PATH."
    }

    Write-Host "Done! Run 'eyesafe tune' to calibrate your terminal, or 'eyesafe install-hook' to auto-apply on startup."
} finally {
    Remove-Item -Recurse -Force -ErrorAction SilentlyContinue $TmpDir
}
