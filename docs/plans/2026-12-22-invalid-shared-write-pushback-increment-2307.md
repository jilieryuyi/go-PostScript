# Increment 2307 — Invalid shared-write count preserves queued pushback

## Scope
Audit the shared ReadWrite File write contract after Increment 2258–2262, focusing on invalid writer counts when a wrapper-level unread byte is queued and the input endpoint is already at EOF.

## Findings
- `File.write` validates the host writer count before clearing the queued pushback byte or reopening shared EOF.
- Existing coverage verified invalid shared counts do not reopen an exhausted reader, but did not combine that state with a queued pushback byte.
- No production defect was demonstrated; preserve the current implementation and add a focused regression.

## Changes
- [x] Add a deterministic shared endpoint fixture that returns one input byte, then EOF, and reports an invalid write count.
- [x] Extend the existing `object/object_test.go` file with a regression asserting the invalid write leaves the queued byte readable, does not report new availability, and preserves terminal EOF after the byte is consumed.
- [x] Keep tests grouped in the existing Object module test file; no new test file.
- [ ] Run the focused Object regression and `go test ./object -count=1`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- [x] Ignore CI results per project instruction.

## Validation
- Source/test authoring: complete.
- Runtime test execution: pending; the remote GitHub editing interface does not provide a local Go workspace.
- Do not report tests as passing until executed locally.

## Commit
- Test: `633f71fdc82db4cccab8cda1fbb520a441bde4ad`.
