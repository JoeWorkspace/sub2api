param(
    [string]$EnvFile = ".env.local"
)

$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$envPath = Join-Path $scriptDir $EnvFile

if (-not (Test-Path $envPath)) {
    throw "Env file not found: $envPath. Copy .env.local.example to .env.local first."
}

function Set-EnvFromFile {
    param([string]$Path)

    foreach ($line in Get-Content $Path) {
        $trimmed = $line.Trim()
        if ($trimmed.Length -eq 0 -or $trimmed.StartsWith("#")) {
            continue
        }

        $separatorIndex = $trimmed.IndexOf("=")
        if ($separatorIndex -lt 1) {
            continue
        }

        $name = $trimmed.Substring(0, $separatorIndex).Trim()
        $value = $trimmed.Substring($separatorIndex + 1)

        if (
            ($value.StartsWith('"') -and $value.EndsWith('"')) -or
            ($value.StartsWith("'") -and $value.EndsWith("'"))
        ) {
            $value = $value.Substring(1, $value.Length - 2)
        }

        Set-Item -Path "Env:$name" -Value $value
    }
}

Push-Location $scriptDir
try {
    Set-EnvFromFile -Path $envPath

    if (-not $env:GOARCH) {
        $env:GOARCH = "amd64"
    }
    if (-not $env:GOCACHE) {
        $env:GOCACHE = Join-Path $scriptDir ".local-run\\.gocache"
    }
    if (-not $env:GOMODCACHE) {
        $env:GOMODCACHE = Join-Path $scriptDir ".local-run\\.gomodcache"
    }
    if (-not $env:DATA_DIR) {
        $env:DATA_DIR = "./.local-data"
    }

    New-Item -ItemType Directory -Force -Path $env:GOCACHE | Out-Null
    New-Item -ItemType Directory -Force -Path $env:GOMODCACHE | Out-Null
    New-Item -ItemType Directory -Force -Path $env:DATA_DIR | Out-Null

    Write-Host "Using env file: $envPath"
    Write-Host "DATA_DIR: $env:DATA_DIR"
    Write-Host "GOCACHE: $env:GOCACHE"
    Write-Host "GOMODCACHE: $env:GOMODCACHE"
    Write-Host "Frontend embed: enabled"

    $frontendDist = Join-Path $scriptDir "internal\\web\\dist\\index.html"
    if (-not (Test-Path $frontendDist)) {
        throw "Frontend assets not found: $frontendDist. Run 'npm run build' in the frontend directory first."
    }

    go run -tags embed ./cmd/server
}
finally {
    Pop-Location
}
