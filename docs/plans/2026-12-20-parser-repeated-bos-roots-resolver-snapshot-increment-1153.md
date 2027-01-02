# Increment 1153 — Repeated BOS token roots under Resolver-time source mutation

- **Branch:** `main`
- **Status:** regression committed; formatting, execution, and CI verification pending.
- **Goal:** Extend the BOS snapshot contract from a single token root to repeated references to one identical caller-owned BOS node. The same payload appears at several Token positions while a separate encoded-name BOS triggers a Resolver callback that mutates the original node header and complete object-table backing.
- [x] Add `TestParserRepeatedBOSTokenRootsShareSnapshotDuringResolverMutation` to `parser/parser_test.go`; keep Parser tests consolidated.
- [x] Construct one nested BOS node with a visible top-level integer and a capacity-only record, plus an outer encoded-name BOS.
- [x] Place the exact same nested BOS pointer in three Token roots and exercise all four positions of the Resolver-triggering token among those roots.
- [x] In Resolver, mutate all scalar fields of the nested BOS, nil its object-table header, and overwrite visible and capacity-only source records.
- [x] Assert all three parser token roots point to one shared detached clone, not the caller node; assert original BOS metadata, len/cap, visible value, and capacity-tail value remain intact.
- [x] Parse and verify all repeated roots materialize the original integer, the Resolver name is resolved exactly once, and cached Parse remains stable.
- [x] Update plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser test, `go test ./...`, and inspect Go CI / Runner Diagnostic. Execution evidence pending; queued or cancelled jobs are not passes.
- **No new test file** and no production changes unless the regression exposes a defect.

- Test commit: `214cc6e79df3803c60b84bff4b4725abb3d1753a`.

- CI snapshot for Increment 1153 test commit `214cc6e79df3803c60b84bff4b4725abb3d1753a`: Go CI run `50541097958` is pending; Runner Diagnostic run `50541097934` is queued. Increment 1152 Go CI run `50540813929` has since completed as cancelled; its Runner Diagnostic run `50540813928` remains queued with job `155948022982` not started. No gofmt or test execution evidence is available; validation remains pending.

- Follow-up cleanup: removed an unused local counter from the regression before validation. Corrected test commit: `214cc6e79df3803c60b84bff4b4725abb3d1753a`. CI for the earlier test commit `0bb50c92c00dde31479cfefea2899e5fe4bc9d04` is not evidence for this corrected commit; new commit workflow state is tracked separately.

- Corrected test commit CI snapshot (`214cc6e79df3803c60b84bff4b4725abb3d1753a`): Go CI run `50541225334` is pending with no jobs allocated; Runner Diagnostic run `50541225373` is queued with job `155949304174` not started. No test runner execution evidence yet.
