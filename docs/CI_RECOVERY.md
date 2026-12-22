# GitHub Actions CI recovery

This repository's automatic Go CI and runner-diagnostic runs have remained pending/queued before any job step starts. Use this runbook to create fresh, explicitly dispatched runs and capture actionable evidence.

## Manual dispatch

All three workflows below declare `workflow_dispatch` and target the `main` branch.

### 1. Full Go CI

1. Open the repository's **Actions** tab.
2. Select **Go CI**.
3. Open **Run workflow**, select branch `main`, and confirm **Run workflow**.
4. Record the run ID and wait for the first job step.

This workflow checks Go formatting, runs `go test ./...`, generates independent Lexer and Parser coverage profiles, enforces 100.0% statement coverage for both packages, runs the race detector and fuzz targets, uploads diagnostics, and runs `go vet ./...`.

### 2. Runner allocation diagnostic

1. Select **Runner Diagnostic** in the Actions tab.
2. Open **Run workflow**, select branch `main`, and confirm **Run workflow**.
3. Check whether the first step, **Confirm lightweight hosted runner started**, begins.

The workflow uses `ubuntu-slim` and runs the complete tests and package coverage checks. It is independent of the standard Go CI concurrency group.

### 3. Focused coverage-only workflow

1. Select **Parser and Lexer Coverage**.
2. Open **Run workflow**, select branch `main`, and confirm **Run workflow**.
3. When complete, download the `parser-lexer-coverage` artifact.
4. Inspect `lexer.cover` and `parser.cover` with `go tool cover -func`.

This workflow is useful when coverage profiles are the immediate priority.

## Evidence to capture when runs remain queued

For each fresh run, record:

- Workflow name and run ID.
- Creation time and latest status.
- Whether a job has been allocated.
- Whether the first diagnostic step has started.
- Job logs, if any.
- Whether coverage artifacts were produced.

If a run remains queued without job allocation, treat it as an Actions scheduling/runner-allocation issue. Check [GitHub Status](https://www.githubstatus.com/) and escalate with the run IDs and timestamps through repository administration or GitHub Support. Do not infer an application-code failure from a run that never starts.

## Validation policy

- Never report tests, race, fuzz, vet, formatting, or coverage as passing unless the corresponding job output confirms it.
- Keep the Lexer and Parser statement-coverage requirement at **100.0%**.
- Select follow-up code and tests from real failing output or `go tool cover -func` reports.
- Keep tests grouped in their existing module test files (`lexer/lexer_test.go` and `parser/parser_test.go`) unless a distinct package boundary requires otherwise.
- Do not create empty source commits or weaken CI gates merely to trigger another run.

## Increment 1163 — current recovery boundary
- The connected GitHub integration can inspect runs and rerun existing failed/cancelled jobs, but it does not expose `workflow_dispatch`.
- Recent cancelled Go CI runs inspected in Increment 1163 returned zero jobs. There is no job identifier for a targeted rerun or log retrieval.
- An authorized repository operator must manually dispatch `Go CI`, `Runner Diagnostic`, and, if needed, `Parser and Lexer Coverage` on `main`. After dispatch, capture run IDs, runner-startup steps, job logs, and coverage artifacts.
- Do not weaken the 100.0% Lexer/Parser statement coverage gates to work around runner scheduling.

## Increment 1164 — queue still has no executable job
- Diagnostic job `155952632905` remains queued with no steps or logs URL. Go CI run `50542294870` has no jobs and no artifacts.
- The connected integration can inspect and rerun existing jobs but cannot dispatch a workflow. There is no failed job to rerun in this state.
- Authorized repository operator action is still required: manually dispatch Go CI and Runner Diagnostic on `main`; dispatch focused Parser and Lexer Coverage if profiles are not produced by Go CI.
- Capture run IDs, runner startup output, test logs, and both coverage profiles. Preserve the 100.0% gates.

## Increment 1165 — improved failure evidence
- The canonical `go-ci-diagnostics` artifact now includes logs for all three fuzz targets and `go vet`, in addition to baseline tests, parser coverage, and race output.
- Each logged Fuzz/Vet command exits with the underlying Go command status captured from `PIPESTATUS[0]`; piping through `tee` does not suppress failures.
- After a runner starts, download this artifact to inspect complete Fuzz/Vet output even when later workflow steps fail.

- Increment 1165 workflow change triggered Go CI `50544361661` (pending, zero jobs) and Runner Diagnostic `50544361663` (job `155959082463` queued). The updated logging has not executed yet; check these runs for runner startup and artifact upload once allocation recovers.

## Increment 1166 — ensure Vet output is uploaded
- The diagnostic artifact upload was moved after `go vet`; previously, the artifact step ran too early to include `vet.log`.
- The upload remains guarded by `if: always()` and includes all existing diagnostics.
- Verify the downloaded `go-ci-diagnostics` artifact contains `vet.log` when a runner successfully executes the workflow.

## Increment 1167 — prevent diagnostic queue amplification
- Actions reported 131 queued runs, dominated by the auxiliary Runner Diagnostic workflow, which previously ran on every relevant push/PR in parallel with canonical Go CI.
- Runner Diagnostic now uses only `workflow_dispatch`; invoke it manually when runner allocation needs isolated diagnosis.
- Canonical Go CI remains the automatic validation path. No quality gate was removed.
- This stops future automatic diagnostic enqueues but does not cancel the pre-existing backlog. Monitor queued/in-progress runs and require actual logs/artifacts before claiming validation.


## Increment 1175 — stale run follow-up (2026-12-20)
- Go CI run `50545815023` remains Pending with zero jobs and zero artifacts; created 2026-12-19 22:07:24 UTC.
- Runner Diagnostic run `50544561171` remains Queued with one job that has not started. Related cancelled Go CI runs have no jobs to rerun.
- The canonical workflow currently sets `cancel-in-progress: false`; do not assume concurrency cancellation caused the pending run.
- The connected GitHub integration can inspect runs and rerun existing failed/cancelled jobs, but cannot dispatch `workflow_dispatch`. An authorized repository operator must manually dispatch Go CI on `main`.
- The execution container has Go 1.23.2 but no repository checkout; clone is blocked by `github.com` DNS resolution. No local test result is available.
- GitHub Status showed no incident reported for Dec 19, while recent community reports describe other zero-job queued runs. This is context, not proof of this repository's root cause. See [GitHub Status](https://www.githubstatus.com/) and [community report #215805](https://github.com/orgs/community/discussions/215805).

## Increment 1176 — isolate the canonical Go CI concurrency group
- On `main`, changed only the canonical Go CI concurrency group from `go-postscript-ci-${{ github.ref }}` to `go-postscript-ci-v2-${{ github.ref }}` to test whether the stale group was holding up fresh runs.
- The workflow-file push created Go CI run `50546517568` for commit `40e489e8bf5492648f78b8ed7a5dfb1199709846`. It has one `test` job (`155965810905`), unlike old run `50545815023`, which remains Pending with zero jobs.
- The new run and job are still Queued; there are no started steps, logs, or artifacts. The group isolation generated a fresh job record but has not yet demonstrated runner allocation or validation.
- Do not continue renaming groups without new evidence. Preserve all validation commands and the 100.0% Lexer/Parser coverage gates; inspect runner logs and coverage artifacts only after the job starts.

## Increment 1177 — runner status and validation fallback
- Rechecked Go CI run `50546517568`: still Queued; job `155965810905` has no started steps, logs, or artifacts. Runner Diagnostic `50544561171` remains Queued as well.
- Concurrency-group isolation created a real queued job but has not produced runner allocation. Do not keep changing group identifiers without new evidence.
- While waiting, increment 1177 completed a static PLRM audit of numeric and ASCII85 lexical rules; no concrete mismatch justified source changes.
- Full tests, race, fuzz, vet, and both 100.0% coverage gates remain unverified until a runner starts.

## Increment 1178 — runner status and Parser validation fallback
- Go CI `50546517568` remains Queued with job `155965810905` unstarted; older Go CI `50545815023` remains Pending; Runner Diagnostic `50544561171` remains Queued. No logs, steps, or artifacts are available.
- Increment 1178 continued Parser work through a static review of composite/dictionary grammar and BOS graph materialization. Existing `parser/parser_test.go` already has focused regression coverage for the reviewed boundaries.
- Do not report tests or coverage as passing without runner output. Preserve the 100.0% gates and use actual coverage data when execution becomes available.

## Increment 1179 — runner status and integration audit fallback
- Go CI `50546517568` remains Queued with job `155965810905` unstarted; older Go CI `50545815023` remains Pending; Runner Diagnostic `50544561171` remains Queued. No logs, steps, or artifacts are available.
- Increment 1179 continued source work through a static audit of Lexer/Parser source-position integration, including UTF-8 byte columns, mixed newline handling, opaque binary payload CRLF boundaries, synthetic positions, EOF spans, and diagnostics.
- Existing consolidated tests cover these paths. No confirmed bug justified a source patch.
- Preserve all CI gates and 100.0% coverage requirements; do not claim runtime validation until runner output exists.


## Increment 1195 — current coverage evidence check (2026-12-20)
- Rechecked Go CI run `50550066755` (#3299), triggered by code commit `94c3ac935d65a85be86b5f66ad2229230d21f9f6`: status Pending, zero allocated jobs, and zero workflow artifacts.
- The same code commit has no started job or test output. A documentation-only HEAD does not trigger the push workflow because its path filters exclude Markdown.
- The available GitHub integration can inspect runs/jobs/artifacts and rerun existing failed jobs, but cannot dispatch `workflow_dispatch`. Since this run has no jobs, there is no failed job to rerun.
- An authorized repository operator must manually dispatch **Go CI** on `main`; dispatch **Parser and Lexer Coverage** if the canonical run does not produce both profiles.
- No Lexer/Parser coverage percentage is available. Preserve the 100.0% gates and choose follow-up changes only from real `go tool cover -func` output or a concrete failing test.
- Plan: `docs/plans/2026-12-20-coverage-evidence-recovery-increment-1195.md`.

## Increment 1197 — CI runner allocation recheck (2026-12-20)
- Rechecked the latest 15 Actions runs. Go CI `50550066755` remains the newest run; there is no newer dispatch or push run.
- Run `50550066755` is still Pending (attempt 1), with no job records, no artifacts, and no updated execution after its initial run start. This is a pre-job allocation stall, not a test failure.
- Both Go CI and Parser and Lexer Coverage workflows are enabled and define `workflow_dispatch`. Go CI concurrency has `cancel-in-progress: false`; its first job step records hosted-runner metadata, and coverage/report/artifact steps run with `always()` after a runner starts.
- The linked GitHub connection has repository admin/push permission, but the available Actions tool surface has no workflow-dispatch operation; it can inspect runs and rerun existing failed jobs only. The pending run has no failed job to rerun.
- Plan: `docs/plans/2026-12-20-ci-runner-allocation-recheck-increment-1197.md`.

## Increment 2253 — Windows local Go test disk recovery (2026-12-22)
The latest local report still fails while the Windows linker/compiler writes build artifacts. Before changing source, make the actual Go workspace/cache locations explicit. In PowerShell, replace `E:` below with a volume that has ample free space:

```powershell
# Check the destination volume before using it.
Get-PSDrive E
New-Item -ItemType Directory -Force E:\go-tmp, E:\go-cache | Out-Null

# If the default C: Go cache is the space consumer, clear only Go's rebuildable
# cache while the old/default GOCACHE is still in effect.
Remove-Item -Recurse -Force (go env GOCACHE)
go clean -testcache

# Redirect both Go temporary work and cache, plus child-process temp paths.
$env:GOTMPDIR = 'E:\go-tmp'
$env:GOCACHE = 'E:\go-cache'
$env:TEMP = 'E:\go-tmp'
$env:TMP = 'E:\go-tmp'

# Verify the effective paths and free space before starting the build.
go env GOTMPDIR GOCACHE
Get-PSDrive E

# Run the focused object regressions first, then the full suite serially.
go test -p 1 ./object -count=1 -v -timeout 10s
go test -p 1 ./... -count=1 -v -timeout 10s
```

Do not mark tests as passing until both commands finish successfully. If the focused object package exposes an assertion failure, capture the complete failure and fix that specific behavior before the full suite. If the linker/compiler still reports disk exhaustion, verify that the selected drive has enough free space and that the printed Go paths point to it. This is a local environment recovery path; hosted CI results remain excluded per user instruction.


## Increment 2256 — parallel Go test build exhausts Windows disk (2026-12-22)

The latest local command, `go test ./... -count=1 -v -timeout 10s`, did not reach a complete test run. The Windows linker could not extend `$WORK\\b136\\parser.test.exe`, and the Go compiler could not write package archives for `object` and `vm`; each reported `There is not enough space on the disk`. This is a temporary-workspace/storage failure, not evidence of a source compile error or failing assertion. Ignore the partial package output and do not edit production code to address it.

Use a volume with ample free space for both Go's temporary build workspace and cache. In PowerShell (replace `E:` with the actual roomy volume):

```powershell
Get-PSDrive C, E
New-Item -ItemType Directory -Force E:\\go-tmp, E:\\go-cache | Out-Null
$env:GOTMPDIR = 'E:\\go-tmp'
$env:GOCACHE = 'E:\\go-cache'
$env:TEMP = 'E:\\go-tmp'
$env:TMP = 'E:\\go-tmp'
go env GOTMPDIR GOCACHE GOMODCACHE
Get-PSDrive E

# Reduce simultaneous linker/compiler temporary files.
go test -p 1 ./object -count=1 -v -timeout 10s
go test -p 1 ./... -count=1 -v -timeout 10s
```

If the Go module cache (`go env GOMODCACHE`) is also on a nearly full volume, move or repopulate it on a volume with sufficient space before retrying; do not delete module source/cache blindly. `-p 1` reduces concurrent package builds but does not replace the need for free space. Preserve the complete output of each command. Mark runtime validation complete only after the focused and full commands finish with exit code zero. CI results remain ignored per project instruction.


## Increment 2257 — repeated disk-full report; verify the active Windows temp path first (2026-12-22)

The follow-up report repeats the same three disk-full build errors and still shows the original parallel command `go test ./...` rather than the documented serial command. Before retrying, verify that the current PowerShell process actually points Windows temporary files and Go's build cache at the roomy volume. Merely creating `E:\\go-tmp` does not move `$WORK` unless the environment variables are set in the same shell before invoking Go.

Run this block in one PowerShell window, replacing `E:` with a volume that has sufficient free space:

```powershell
$env:TEMP = 'E:\\go-tmp'
$env:TMP = 'E:\\go-tmp'
$env:GOTMPDIR = 'E:\\go-tmp'
$env:GOCACHE = 'E:\\go-cache'
New-Item -ItemType Directory -Force $env:TEMP, $env:GOCACHE | Out-Null

# These must show E:\\go-tmp and E:\\go-cache before running go test.
$env:TEMP
$env:TMP
[System.IO.Path]::GetTempPath()
go env GOTMPDIR GOCACHE GOMODCACHE
Get-PSDrive C, E

# Keep these commands in this same PowerShell process.
go test -p 1 ./object -count=1 -v -timeout 10s
if ($LASTEXITCODE -ne 0) { throw "object tests failed: $LASTEXITCODE" }
go test -p 1 ./... -count=1 -v -timeout 10s
if ($LASTEXITCODE -ne 0) { throw "full suite failed: $LASTEXITCODE" }
```

If `[System.IO.Path]::GetTempPath()` still prints a C: path, stop: the environment is not configured for this shell, so do not launch another full build. If it prints E: but disk errors persist, inspect free space on E: and the reported `GOMODCACHE` volume; the module cache and temporary workspace both need capacity. The repeated original command alone provides no evidence that the prior relocation/serial workaround was applied. No source changes are justified by this failure. CI results remain ignored.
