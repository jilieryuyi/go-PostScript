# Increment 5060 — compact PDF font resource sharing indexes

## Motivation

The multi-page PDF serializer retained ToUnicode payload slice headers in multiple indexes even though the canonical `pdfSerializedFont` map already owns the same backing payload. This did not duplicate the underlying byte arrays, but it added redundant references and made the sharing indexes carry data they did not need to own.

## Changes

- Removed `toUnicode []byte` from `pdfSharedFontIndexEntry`. Exact font-sharing comparisons now resolve the canonical payload through `fontObjects[candidate.object].ToUnicode`.
- Replaced `pdfToUnicodeReference.payload` with `fontObject`. ToUnicode CMap deduplication resolves the canonical bytes through `fontObjects[candidate.fontObject].ToUnicode`.
- Kept SHA-256 digest bucketing and Context-aware exact byte comparison unchanged. Digest collisions therefore remain protected by full payload equality.
- No payload copies were introduced; the change reduces redundant slice-header references in indexes.

## Validation

- The user reported `go test ./... -json -timeout=300s` passing on exact parent HEAD `1b8ba0c64ab4a4bf0238b936249bf5de1e0dc902`, verifying Increment 5059.
- Increment 5060 was committed afterward and has not been tested in a Go environment.
