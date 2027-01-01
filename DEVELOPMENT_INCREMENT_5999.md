# Development Increment 5999: Malformed dictionary copy payloads are atomic

## Goal
Verify VM dictionary `copy` rejects malformed source and destination payloads without consuming operands or mutating the valid dictionary involved.

## Changes
- Add table-driven regressions for malformed source and malformed destination dictionary objects.
- Assert the expected validation error, exact operand-stack preservation, and unchanged valid dictionary contents.

## Validation
Run:

```sh
go test ./vm -run '^TestDictionaryCopyMalformedPayloadPreservesStackAndValidDictionary$' -count=1 -timeout=120s
```

Local execution is pending.
