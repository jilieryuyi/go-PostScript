[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"
$repoRoot = Split-Path -Parent $PSScriptRoot
Set-Location $repoRoot

function Get-GitValue([string[]] $GitArgs) {
    $value = & git @GitArgs
    if ($LASTEXITCODE -ne 0) {
        throw "git $($GitArgs -join ' ') failed with exit code $LASTEXITCODE"
    }
    return (($value | Out-String).Trim())
}

Write-Host "Repository: $repoRoot"
Write-Host "Module:     $(go env GOMOD)"
Write-Host "Branch:     $(Get-GitValue @('branch', '--show-current'))"
Write-Host "HEAD:       $(Get-GitValue @('rev-parse', 'HEAD'))"

$originMain = Get-GitValue @('rev-parse', '--verify', 'origin/main')
$head = Get-GitValue @('rev-parse', 'HEAD')
Write-Host "origin/main:$originMain"
if ($head -ne $originMain) {
    Write-Warning "HEAD differs from origin/main. This may be intentional, but the checkout is not the exact remote main revision."
}

$status = Get-GitValue @('status', '--short', '--branch')
Write-Host "Worktree:"
Write-Host $status

$goMod = (Resolve-Path (Join-Path $repoRoot 'go.mod')).Path
$reportedModule = (go env GOMOD).Trim()
if ([IO.Path]::GetFullPath($reportedModule) -ne [IO.Path]::GetFullPath($goMod)) {
    throw "Go is resolving a different module. Expected '$goMod', got '$reportedModule'."
}

$pdfPath = Join-Path $repoRoot 'render/pdf.go'
$pdf = [IO.File]::ReadAllText($pdfPath)

# Compare the exact local file bytes (Git blob hash) with origin/main. This
# catches stale files and local edits even when helper-name counts look valid.
$localPDFBlob = Get-GitValue @('hash-object', 'render/pdf.go')
$remotePDFBlob = Get-GitValue @('rev-parse', 'origin/main:render/pdf.go')
Write-Host "render/pdf.go local blob:  $localPDFBlob"
Write-Host "render/pdf.go main blob:   $remotePDFBlob"
if ($localPDFBlob -ne $remotePDFBlob) {
    throw "Local render/pdf.go differs from origin/main. Preserve local changes, inspect 'git diff origin/main -- render/pdf.go', and reconcile before running PDF tests."
}

$headPDFBlob = Get-GitValue @('rev-parse', 'HEAD:render/pdf.go')
Write-Host "render/pdf.go HEAD blob:   $headPDFBlob"
if ($headPDFBlob -ne $remotePDFBlob) {
    throw "HEAD tracks a different render/pdf.go revision than origin/main. Inspect commit ancestry and fast-forward only if safe."
}
$checks = @(
    @{ Name = 'dictionary-key counter closure'; Pattern = '(?m)^\s*countPDFDictionaryKeys\s*:=\s*func\('; Expected = 1 },
    @{ Name = 'pdfObjectExtent type'; Pattern = '(?m)^type\s+pdfObjectExtent\s+struct\s*\{'; Expected = 1 },
    @{ Name = 'extent sorter'; Pattern = '(?m)^func\s+sortPDFObjectExtentsContext\s*\('; Expected = 1 }
)

$failed = $false
foreach ($check in $checks) {
    $count = [regex]::Matches($pdf, $check.Pattern).Count
    $ok = $count -eq $check.Expected
    Write-Host ("{0}: {1} (expected {2})" -f $check.Name, $count, $check.Expected)
    if (-not $ok) { $failed = $true }
}

if ($failed) {
    throw "render/pdf.go does not contain the repaired helper declarations exactly once. Do not run PDF tests against this checkout."
}

Write-Host "PDF source preflight passed: local file, HEAD file, and origin/main file are byte-identical. This does not run Go tests or vet."
