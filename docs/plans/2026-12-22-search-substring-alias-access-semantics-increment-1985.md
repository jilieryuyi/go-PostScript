# Increment 1985 — Search substring alias and access semantics

## Findings
The VM search operator creates pre, match, and post results by calling `String.Slice` on the source string. The views share backing bytes while each view retains its own access attribute.

## Regression coverage
- Execute `search` through the VM and verify exact PostScript result stack order.
- Verify pre/match/post payload types and contents.
- Mutate match and post views and assert the source bytes change at the corresponding offsets.
- Restrict the original source after search and assert returned views retain their own ReadWrite access.
- Mutate a returned view after source restriction and verify the shared source bytes still reflect the change.
- Keep tests in `vm/vm_test.go`; no new test file and no production behavior change.

## Progress
- [x] Audit search substring creation.
- [x] Add VM-level alias/access regression.
- [x] Update development plan, status, and log.
- [ ] Run gofmt, focused/full tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Confirm terminal CI result for source SHA `c144dc843a06f906e175d5abb952a9654c10e577`.

## Validation note
The test is committed directly to main. Local Go validation was not run in this workflow; CI must validate the exact source commit. No passing result is claimed.
