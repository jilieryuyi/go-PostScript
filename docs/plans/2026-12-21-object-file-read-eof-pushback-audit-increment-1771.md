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
- [ ] GitHub Actions CI (#5131–#5133 queued; latest test commit is a96a2c3).

## Dependency / CI
- First reconcile Go CI run #5131 (run 50832377408), source SHA db0c1fe6ed8162230824cd214b42478336506dc6.
- At latest inspection, runs #5131, #5132, and #5133 are queued and each test job has zero executed steps.
- Avoid another source push until this run reaches a terminal state; documentation-only planning commits are outside the narrowed CI path filters.

## File organization
- Keep all related regression cases in object/object_test.go.
- Do not create a separate test file for this audit.


## Follow-up regression
- [x] Added a larger-buffer Read case while pushback and deferred EOF are pending; the pushed-back byte must be returned alone.
- [ ] Formatting, focused/full tests, race, fuzz, Vet, coverage, and hosted CI remain pending.
