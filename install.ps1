param([switch]$NoStart, [switch]$NoSkill)
$ErrorActionPreference = 'Stop'
$arch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant()
if ($arch -eq 'x64') { $arch = 'amd64' }
if ($arch -notin @('amd64','arm64')) { throw "Unsupported architecture: $arch" }
$archive = "openbridge-windows-$arch.zip"
$base = 'https://github.com/60ke/openBridge/releases/latest/download'
$temp = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid().ToString())
$root = Join-Path $env:USERPROFILE '.openbridge'
$exe = Join-Path $root 'bin/openbridge.exe'
New-Item $temp -ItemType Directory | Out-Null
try {
    Invoke-WebRequest "$base/$archive" -OutFile "$temp/$archive"
    Invoke-WebRequest "$base/SHA256SUMS" -OutFile "$temp/SHA256SUMS"
    $hash = (Get-FileHash "$temp/$archive" -Algorithm SHA256).Hash.ToLowerInvariant()
    if ((Get-Content "$temp/SHA256SUMS") -cnotcontains "$hash  $archive") { throw 'Checksum mismatch' }
    Expand-Archive "$temp/$archive" "$temp/release"
    New-Item "$root/bin","$root/data" -ItemType Directory -Force | Out-Null
    if ((Test-Path "$root/repo/.openbridge-data/pairing.json") -and !(Test-Path "$root/data/pairing.json")) {
        Copy-Item "$root/repo/.openbridge-data/pairing.json" "$root/data/"
    }
    if (Get-ScheduledTask -TaskName OpenBridge -ErrorAction SilentlyContinue) {
        Stop-ScheduledTask -TaskName OpenBridge
    }
    Copy-Item "$temp/release/openbridge.exe" $exe -Force
    if (!$NoSkill) {
        $cfg = if ($env:CODEX_HOME) { $env:CODEX_HOME } else { "$env:USERPROFILE/.codex" }
        New-Item "$cfg/skills/openbridge-webbridge" -ItemType Directory -Force | Out-Null
        Copy-Item "$temp/release/SKILL.md" "$cfg/skills/openbridge-webbridge/" -Force
    }
    if (!$NoStart) {
        & $exe service install
        if ($LASTEXITCODE) { throw 'Service installation failed' }
        $ready = $false
        for ($i=0; $i -lt 20; $i++) {
            & $exe status
            if (!$LASTEXITCODE) { $ready = $true; break }
            Start-Sleep -Milliseconds 500
        }
        if (!$ready) { throw 'Service did not become ready' }
    }
    Write-Output "MCP executable: $exe (argument: mcp)"
} finally { Remove-Item $temp -Recurse -Force }
