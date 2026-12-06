param(
    [string]$OutputPath
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$settings = @{}
foreach ($name in @('GOOS', 'GOARCH', 'CGO_ENABLED')) {
    $settings[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}
if ($OutputPath) {
    $OutputPath = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($OutputPath)
}

Push-Location -LiteralPath $root
try {
    $target = @(go env GOHOSTOS GOHOSTARCH)
    if ($LASTEXITCODE -ne 0) { throw 'Could not determine the Go host platform.' }

    $env:GOOS = $target[0]
    $env:GOARCH = $target[1]
    $env:CGO_ENABLED = '0'
    $windows = $env:GOOS -eq 'windows'
    if (-not $OutputPath) {
        $name = if ($windows) { 'goyui-studio.exe' } else { 'goyui-studio' }
        $OutputPath = Join-Path (Join-Path $root 'dist') $name
    }

    $outputDir = Split-Path -Parent $OutputPath
    [void][IO.Directory]::CreateDirectory($outputDir)
    if ($windows) {
        go run -buildvcs=false ./internal/cmd/gogpu-patch build -buildvcs=false -o $OutputPath ./examples/showcase
    } else {
        go build -buildvcs=false -o $OutputPath ./examples/showcase
    }
    if ($LASTEXITCODE -ne 0) { throw "GoYUI Studio build failed with exit code $LASTEXITCODE." }
    Write-Output $OutputPath
} finally {
    foreach ($name in $settings.Keys) {
        [Environment]::SetEnvironmentVariable($name, $settings[$name], 'Process')
    }
    Pop-Location
}
