# Increment 5840 — defer FlateDecode initialization and fix dictionary pair accounting

## Latest test evidence

Root `debug.log` at `38bdf055b98e0cd06bcb0e5faa8790c271a08854` reports:
- The VM dictionary regression fails because the continuation expected one key/value pair for every two source children. PostScript dictionary contents are executable operand sequences: operators such as `add` reduce the number of operands, so the resulting stack count—not parser child count—defines the key/value pairs.
- The real EPS fails with `zlib: invalid header`. Its `/DataSource cairo_ascii85_file /FlateDecode filter` is constructed while evaluating the image dictionary, before the subsequent `cairo_image` operator and encoded payload. Eager `zlib.NewReader` consumes PostScript syntax instead of the later image bytes.

## Changes

- Dictionary literal completion now derives pair count from the operand-stack delta at `>>` execution time and rejects odd operand counts.
- FlateDecode is now lazy: constructing a filter does not read the source; zlib initialization occurs on the first DataSource read, after the interpreter has executed intervening PostScript operators.
- Added regressions for executable dictionary values, deferred Flate source consumption, and the VM ASCII85→Flate chain with intervening PostScript syntax.

## Validation

```sh
go test ./vm ./filters -run '^(TestInterpreterExecutesDictionaryLiteralValues|TestFilterOperatorFlateDecodeDefersCurrentFileRead|TestFlateReaderDefersSourceReadUntilFirstRead)$' -count=1 -v -timeout=120s
go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85Image$' -count=1 -v -timeout=120s
```

Local execution is pending; no test pass is claimed.
