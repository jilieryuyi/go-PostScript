# Increment 2013 — Copy operator incomplete-source atomicity

## Scope
Close the missing-source operand gap across the composite branches of VM copy dispatch.

## Added regression cases
- Valid Array, String, Dictionary, and Procedure destination with no source operand.
- Malformed Array, String, and Dictionary destination payload with no source operand.

## Acceptance criteria
- Each invocation returns an error and does not panic.
- The complete operand stack remains unchanged.
- Tests are grouped in vm/vm_test.go.
- No production code change without a demonstrated defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector and configured fuzz tests
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

## Status
Regression tests committed; local Go validation has not been executed.
