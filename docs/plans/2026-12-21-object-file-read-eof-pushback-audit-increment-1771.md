# Increment 1771 — Read EOF/data/pushback state audit

## Goal
Audit the state transitions when an underlying Reader returns data together with io.EOF, especially when callers use UnreadByte and BytesAvailable before the deferred EOF is observed.

## Scope
- Trace File.Read data-plus-EOF handling and deferred EOF delivery.
- Verify UnreadByte can replay the last delivered byte exactly once without losing EOF.
- Verify BytesAvailable reports pending pushback consistently before and after EOF observation.
- Verify input Flush drains only genuinely remaining input and preserves the established EOF contract.
- Compare existing consolidated tests before adding coverage; add only a demonstrated missing case to object/object_test.go.

## Validation
- [ ] gofmt / formatting gate
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI (#5132 queued for current test commit).

## Dependency / CI
- First reconcile Go CI run #5131 (run 50832377408), source SHA db0c1fe6ed8162230824cd214b42478336506dc6.
- At planning time the workflow is queued and the test job has no executed steps.
- Avoid another source push until this run reaches a terminal state; documentation-only planning commits are outside the narrowed CI path filters.

## File organization
- Keep all related regression cases in object/object_test.go.
- Do not create a separate test file for this audit.
