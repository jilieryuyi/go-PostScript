[CmdletBinding()]
param(
    [string] $Timeout = "60s",
    [switch] $Vet
)

$ErrorActionPreference = "Stop"
$repoRoot = Split-Path -Parent $PSScriptRoot
Set-Location $repoRoot

$goMod = Join-Path $repoRoot "go.mod"
if (-not (Test-Path -LiteralPath $goMod)) {
    throw "Repository module file not found: $goMod"
}

$resolvedModule = (go env GOMOD).Trim()
if ([IO.Path]::GetFullPath($resolvedModule) -ne [IO.Path]::GetFullPath((Resolve-Path $goMod).Path)) {
    throw "Wrong Go module selected. Expected '$goMod', got '$resolvedModule'."
}

$rootGoFiles = @(Get-ChildItem -LiteralPath $repoRoot -File -Filter "*.go").Count
Write-Host "Repository: $repoRoot"
Write-Host "Module:     $resolvedModule"
Write-Host "Root Go files: $rootGoFiles"
Write-Host "Running repository-wide tests: go test ./... -timeout=$Timeout"

& go test ./... "-timeout=$Timeout"
if ($LASTEXITCODE -ne 0) {
    throw "Repository-wide go test failed with exit code $LASTEXITCODE"
}

if ($Vet) {
    Write-Host "Running repository-wide vet: go vet ./..."
    & go vet ./...
    if ($LASTEXITCODE -ne 0) {
        throw "Repository-wide go vet failed with exit code $LASTEXITCODE"
    }
}

Write-Host "Requested repository-wide validation commands completed successfully."
