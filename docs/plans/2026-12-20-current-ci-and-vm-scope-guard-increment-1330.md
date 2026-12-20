# Increment 1330 — Current-source CI validation and VM scope-guard audit

## Baseline
- Branch: `main`
- Source HEAD at planning time: `ffb39d07d260fd9ef508246d99bc5d4ff64351b5`.
- Latest Go CI run: #3490 / 50582411346, on the current HEAD. Hosted runner has started; formatting passed; `go test ./...` is running.
- Older run #3488 / 50581136614 targets `86a963b2a33c9dfae14ba384348bf51dacf695fe`, not current HEAD. It failed formatting and race detection; its Lexer and Parser coverage enforcement step passed. Its parser fuzz step was still running at the last check.
- Earlier run #3487 / 50580739645 targets `ac98697882aab970b282c04b036fe9529c7b2412`; it failed formatting, coverage enforcement, race, parser fuzz, token-stream fuzz, and vet. This is stale-source evidence and must not be treated as a current-main failure.
- Workflow log download for the older run returned BlobNotFound; do not invent a root cause where the detailed logs are unavailable.

## Review
- Reviewed increment 1329's registry trust design and the current registry implementation.
- Public `Register` rejects duplicate names; callers cannot replace the standard `begin`/`end` callbacks after trusted registration.
- Trust metadata is private, guarded by the registry mutex, and only assigned by the internal core-registration path.
- Existing regression tests cover custom registries using reserved names for one-step and malformed stack mutations; existing interpreter tests cover normal nested begin/end behavior.
- Tests remain consolidated in `vm/vm_test.go`; no additional test file is justified by this audit.

## Checklist
- [x] Confirm current branch and exact main HEAD.
- [x] Inspect the latest source diff and increment 1329 plan.
- [x] Audit whether public registration can replace a trusted core scope operator.
- [x] Confirm related tests remain grouped in existing module test files.
- [x] Archive this incremental plan before further implementation.
- [ ] Obtain the complete current-source Go CI result for run #3490.
- [ ] If `go test ./...` fails, retrieve the job output and repair the actual failure on `main`.
- [ ] Verify current-source Lexer and Parser statement coverage is 100.0%.
- [ ] Verify current-source race, fuzz, and vet outcomes; distinguish stale-run results from current-source evidence.
- [ ] Mark each validation item complete only after the corresponding run/step reports success.

## Execution policy
Continue independent source work if CI is delayed, but do not make speculative runtime changes from stale failures. Do not rotate workflow concurrency groups without new evidence. Keep tests in the existing package test files and maintain the 100% Lexer/Parser coverage target.

## Validation
Planning and source review only. No test, race, fuzz, vet, or coverage pass is claimed for current HEAD until run #3490 completes.
