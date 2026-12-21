# Increment 1848 — invalid shared writer counts preserve EOF and errors

## Goal
Exercise invalid writer byte counts on a shared ReadWrite endpoint and ensure validation errors do not fabricate progress or clear a previously observed EOF.

## Changes
- Add a configurable invalid-count shared buffer test double.
- Cover negative counts and counts larger than the supplied buffer.
- Verify File.Write returns zero and preserves both the invalid-count diagnostic and underlying writer error through errors.Join.
- Verify EOF and pending-input state remain unchanged.
- Reuse object/object_test.go; no production change or new test file.

## Progress
- [x] Add negative and oversized count cases.
- [x] Assert joined errors preserve the writer error and invalid-count diagnostic.
- [x] Assert invalid counts do not clear EOF or fabricate readable data.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI.

Status: implementation committed; validation pending.
