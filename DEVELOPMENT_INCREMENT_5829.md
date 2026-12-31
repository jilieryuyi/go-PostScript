# Increment 5829: consume the PostScript ASCII85 terminator correctly

## Input test evidence

The latest root `debug.log` at main commit `6f42f25` reports two failures in `filters`: Go's `encoding/ascii85` decoder receives the PostScript `~>` terminator as payload and returns an illegal-data error. The chained ASCII85→Flate test fails for the same reason. Document tests pass; the combined VM run also reports existing image, DeviceN, and planar colorimage regressions.

## Implementation

- Added a bounded terminator adapter that removes exactly the PostScript `~>` marker before passing bytes to Go's ASCII85 decoder.
- The adapter reads at most the two marker bytes, leaves the following PostScript token untouched, and preserves malformed non-terminating tilde sequences for the decoder to reject.
- Added a malformed-terminator regression.

## Validation

Local Go execution is unavailable in this repository-editing session. The change is committed with validation pending; run:

```sh
go test ./filters -count=1 -timeout=60s
```

## Remaining

VM `filter` operator, object.File wrapper and close ownership, DecodeParms, image DataSource integration, and real `brand-parsinta.eps` conversion remain open. No end-to-end fix is claimed.
