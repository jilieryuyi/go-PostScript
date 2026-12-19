# Increment 1159 — Hosted Actions runner backlog investigation

- Branch: `main`
- Scope: investigate persistent GitHub Actions scheduling backlog and define a safe recovery path without weakening validation gates.
- Current code HEAD before this documentation increment: `c020032d5a9de989ff5f4ada020082268227e8c1`.

## Findings
- Go CI run `50542294870` remains `pending` and has zero allocated jobs; it targets code commit `8c04d8af5ee559a431cdc8b064c87ffb6f9102c5`.
- Runner Diagnostic run `50542294853` remains `queued`; job `155952632905` has no steps, logs, or runner allocation.
- Earlier diagnostic runs `50542209044`, `50541959264`, `50541896201`, `50541693403`, and `50541225373` are also queued; their paired Go CI runs were cancelled. This pattern spans both `ubuntu-24.04` and `ubuntu-slim` workflows, so changing only the runner label is not supported by evidence.
- Both workflows already expose `workflow_dispatch`, but the connected GitHub actions surface has no dispatch operation. Retry operations are limited to failed/cancelled jobs and cannot recover the pending run with no jobs.
- A fresh local clone also fails because this execution environment cannot resolve `github.com`.

## Tasks
- [x] Archive this plan before investigation.
- [x] Inspect Go CI and Runner Diagnostic workflow definitions and runner labels.
- [x] Inspect recent workflow run states, target SHAs, job allocation, and artifact availability.
- [x] Confirm no dispatch operation is exposed and no queued job can be retried using the available retry actions.
- [x] Retry local clone as an independent validation route; DNS failure confirmed.
- [x] Preserve 100% Lexer/Parser coverage gates and all existing test, race, fuzz, formatting, and vet checks.
- [ ] Obtain an Actions run with allocated runner and actual step logs.
- [ ] Download Lexer/Parser coverage artifacts and use `go tool cover -func` to select the next code/test increment.
- [ ] Run and record gofmt, `go test ./...`, race, fuzz, and vet results.

## Decision
No source or workflow-label change is justified: both standard and lightweight hosted-runner workflows are stalled before steps begin. Avoid generating empty commits or weakening gates merely to create new runs. Resume code changes as soon as an actual coverage profile or actionable test failure is available.

## Status
Investigation and documentation complete. Hosted-runner execution and runtime validation remain blocked; no tests or coverage are claimed as passing.