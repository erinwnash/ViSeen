$ErrorActionPreference = "Stop"

$InstallDirs = @(
    $(if ($env:VISEEN_INSTALL_DIR) { $env:VISEEN_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "ViSeen\bin" }),
    (Join-Path $env:LOCALAPPDATA "eyesafe\bin")
)

if (Get-Command ViSeen -ErrorAction SilentlyContinue) {
    try { ViSeen uninstall-hook --shell pwsh | Out-Null } catch {}
    try { ViSeen uninstall-hook --shell cmd  | Out-Null } catch {}
    try { ViSeen reset | Out-Null } catch {}
}

# Remove install folders (current + legacy eyesafe)
foreach ($root in @((Join-Path $env:LOCALAPPDATA "ViSeen"), (Join-Path $env:LOCALAPPDATA "eyesafe"))) {
    if (Test-Path $root) {
        Remove-Item -Recurse -Force $root
        Write-Host "Removed $root"
    }
}

# Remove config folders
foreach ($cfg in @((Join-Path $env:APPDATA "viseen"), (Join-Path $env:APPDATA "eyesafe"))) {
    if (Test-Path $cfg) {
        Remove-Item -Recurse -Force $cfg
        Write-Host "Removed $cfg"
    }
}

# Clean User PATH entries
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath) {
    $filtered = ($userPath -split ";") | Where-Object { $_ -ne "" -and ($InstallDirs -notcontains $_) }
    [Environment]::SetEnvironmentVariable("Path", ($filtered -join ";"), "User")
    Write-Host "Cleaned User PATH."
}

Write-Host "ViSeen has been completely removed."
