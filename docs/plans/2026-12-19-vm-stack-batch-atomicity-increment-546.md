# Increment 546 — VM stack batch atomicity

## Goal
Remove remaining per-element mutation loops from stack inspection and execution scheduling paths after complete validation.

## Findings and implementation
- `execstack` and `dictstack` validated destination permissions and capacity, but then wrote entries one at a time with Array.Put. They now commit the complete prepared snapshot using Array.PutRange.
- `pushExecutionObjects` already preflighted total capacity, but then repeated Push calls. It now appends one pre-sized batch after that check, preserving source execution order and preventing partial updates if stack limits are reached.
- Added grouped tests in the existing `vm/vm_test.go` for execstack/dictstack range replacement and preservation of destination tail entries.
- No additional test file created.

## Validation
- Source-level review and remote commit verification only.
- Local gofmt, `go test ./vm`, and `go test ./...` have not been run through this GitHub connection.
- CI will be checked after commit; infrastructure failures do not block subsequent work.

## Checklist
- [x] Convert execstack/dictstack destination updates to validated bulk writes.
- [x] Make execution-stack batch scheduling a single append after capacity preflight.
- [x] Add grouped regression tests in vm/vm_test.go.
- [ ] Run gofmt and Go tests.
- [ ] Record CI outcome.
