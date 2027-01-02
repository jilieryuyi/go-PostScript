# Development Increment 6002: Nil dictionary copy payloads

## Goal
Cover typed-nil dictionary payloads independently from non-dictionary malformed payloads.

## Changes
- Add table-driven cases for nil source and nil destination dictionary pointers.
- Assert the precise malformed-payload error, unchanged operand stack, and unchanged valid dictionary.

## Validation
Run:

```sh
go test ./vm -run '^TestDictionaryCopyNilPayloadPreservesStackAndValidDictionary$' -count=1 -timeout=120s
```

Local execution is pending.
