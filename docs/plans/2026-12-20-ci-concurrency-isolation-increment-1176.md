# Increment 1176 — isolate Go CI from stale concurrency group

## Scope
Attempt a narrowly scoped recovery for the long-pending Go CI run with zero jobs. The workflow currently places all main-branch Go CI runs in one concurrency group. Preserve all validation commands and quality gates; change only the concurrency group identifier so the next workflow run is not serialized behind the stale group.

## Planned
- [ ] Archive this plan before implementation.
- [ ] Change only the Go CI concurrency group name to a new versioned group.
- [ ] Verify the workflow diff contains no changes to test, race, fuzz, vet, artifact, or coverage commands.
- [ ] Confirm the push generated a new Go CI run for the updated workflow commit.
- [ ] Inspect the new run's jobs, first runner step, logs, and artifacts.
- [ ] If a job starts, use its actual output to resume coverage-driven code work; if it remains zero-job Pending, record that the concurrency-group hypothesis was not confirmed.

## Constraints
- Work only on `main`; no feature branches.
- Do not weaken the 100.0% Lexer and Parser statement coverage gates.
- Keep Lexer and Parser tests consolidated in their existing module test files.
- Do not claim tests passed without runner output.
- Treat this as a bounded recovery experiment, not proof that the old run is the root cause.

## Status
Implementation not yet started.
