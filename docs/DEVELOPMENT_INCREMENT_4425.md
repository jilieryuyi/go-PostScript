# Increment 4425 — detect filtered PDF streams by dictionary key

- **Status:** PARTIAL; correction committed, tests not executed locally.
- The user reran both soft-mask length regressions on Increment 4424 and both still failed. Reinspection found the previous guard used `findPDFToken(body, "/Filter")`; that helper applies token-boundary/syntax-position rules unsuitable for recognizing a dictionary key in this context, so the compatibility branch could remain enabled for Flate streams.
- Replaced that detection with the existing top-level PDF dictionary parser: `countPDFDictionaryKeys(body, "Filter") == 0`. The EOL-inclusive compatibility path is now available only when the stream dictionary has no top-level `/Filter` key. Filtered image and soft-mask streams therefore require exact payload lengths.
- Production behavior remains strict; the change narrows a compatibility exception rather than weakening validation.
- **Verification:** Not run. The environment cannot resolve github.com for a local checkout, so neither the focused tests nor full suite has been executed. The user's latest failures are the reason Increment 4424 is not considered validated.
- **Next:** rerun `go test ./render -run 'TestValidatePDFResourceObjectTypes' -count=1` on this commit, then the full suite. If failures persist, instrument the fixture's exact object-8 dictionary and byte positions to establish which validation branch accepts it.
