# Builds bin/Chatveil.exe. Needs Go 1.26+ and Node.js 22+.
param([string]$Version = '')
$ErrorActionPreference = 'Stop'

function Invoke-Step([scriptblock]$Step) {
    & $Step
    if ($LASTEXITCODE) { throw "failed: $Step" }
}

Push-Location $PSScriptRoot
try {
    if (-not (Test-Path frontend/node_modules)) { Invoke-Step { npm --prefix frontend ci --no-audit --no-fund } }
    Invoke-Step { npm --prefix frontend run build --silent }

    # Icon, manifest and version info, which "go build" links in on its own.
    $syso = 'rsrc_windows_amd64.syso'
    if ($Version -or -not (Test-Path $syso)) {
        $info = Get-Content build/info.json -Raw | ConvertFrom-Json
        if ($Version) {
            $info.fixed.file_version = $Version
            $info.info.'0409'.ProductVersion = $info.info.'0409'.FileVersion = $Version
        }
        New-Item -ItemType Directory -Force bin | Out-Null
        $info | ConvertTo-Json -Depth 5 | Set-Content bin/info.json
        $wails = 'github.com/wailsapp/wails/v3'
        $cli = "$wails/cmd/wails3@$(go list -m -f '{{.Version}}' $wails)"
        Invoke-Step { go run $cli generate syso -arch amd64 -icon build/icon.ico -manifest build/wails.exe.manifest -info bin/info.json -out $syso }
    }

    # A running exe cannot be overwritten, but it can be renamed.
    $exe = 'bin/Chatveil.exe'
    Remove-Item bin/*.old -ErrorAction SilentlyContinue
    if (Get-Process Chatveil -ErrorAction SilentlyContinue) {
        if (Test-Path $exe) { Move-Item $exe "bin/Chatveil-$(Get-Date -Format HHmmss).old" }
        Write-Host 'Chatveil is running. Quit it and start it again to get the new build.'
    }

    $env:CGO_ENABLED = '0'
    $flags = '-w -s -H windowsgui'
    if ($Version) { $flags += " -X main.version=$Version" }
    Invoke-Step { go build -tags production -trimpath -ldflags $flags -o $exe . }
    Get-Item $exe | Select-Object Name, @{ n = 'MB'; e = { [math]::Round($_.Length / 1MB, 1) } }
} finally { Pop-Location }
