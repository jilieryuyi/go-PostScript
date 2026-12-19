# Remaining parser fixture span, formatting, and VM Vet cleanup — Increment 950

## Evidence

CI #2889 (commit `155f39d`) identifies:
- Four Parser fuzz token factories are not gofmt-clean because the newly inserted local declarations/return block have excessive indentation.
- `TestParseRejectsMalformedAtomPayloads` omits End positions on the valid prefix and malformed atom tokens, so source-span validation masks the payload validation under test.
- `vm/vm_test.go:23545` still compares a uint64 step count against an int expression after the first comparison was corrected.

## Scope

- Correct indentation in the four targeted Parser fuzz token factories.
- Give the two non-EOF synthetic tokens in the malformed-atom test zero-width source spans.
- Convert the second VM expected step count to uint64.
- No production parser or VM changes.

## Checklist

- [x] Inspect CI #2889 formatting, test, and Vet diagnostics.
- [x] Archive plan before implementation.
- [ ] Correct Parser test formatting and malformed-atom token spans.
- [ ] Correct remaining VM Vet comparison.
- [ ] Update plan/status/log and inspect subsequent CI.

## Acceptance

gofmt, malformed payload tests, and Vet should no longer fail for these deterministic reasons; remaining unrelated Parser fuzz and coverage failures stay tracked.
