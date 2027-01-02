# Increment 5839 — execute PostScript dictionary literals

## Failure observed

The latest root `debug.log` at `bdb10c3d49f91e9ae89edfcc0d207661dbcc0e76` reports that the real `brand-parsinta.eps` conversion reaches the `image` operator but fails because its `<< ... >>` operand has no runtime dictionary payload.

## Change

- Added a VM dictionary-literal continuation. Dictionary children execute in normal source order, then the continuation assembles a runtime `*object.Dictionary`.
- Executable values are resolved before insertion, which is essential for the EPS `/DataSource cairo_ascii85_file /FlateDecode filter` entry.
- The continuation captures the operand-stack boundary, validates key/value cardinality, normalizes string keys, and replaces only the evaluated entries with the runtime dictionary.
- Added `TestInterpreterExecutesDictionaryLiteralValues`, which checks evaluation of arithmetic inside a dictionary value and lookup through `get`.

## Validation

Pending local commands:

```sh
go test ./vm -run '^TestInterpreterExecutesDictionaryLiteralValues$' -count=1 -v -timeout=60s
go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85Image$' -count=1 -v -timeout=120s
```

The GitHub editing session cannot run local Go tests; no test pass is claimed. The real EPS conversion remains IN_PROGRESS until the regression passes.
