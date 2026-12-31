# Increment 5828: streaming ASCII85 and Flate decoder primitives

## Input test evidence

The latest root `debug.log` pulls main through `324a0a593` and runs only the older ProgramStream parser tests (`document 3.047s`, exit 0). It does not contain the Increment 5827 ExecuteAll tests or VM currentfile tests.

## Implementation

Added package `filters`:

- `NewASCII85Reader(io.Reader)` exposes a streaming ASCII85 decoder.
- The decoder's source is wrapped by a one-byte reader to prevent read-ahead beyond the ASCII85 `~>` terminator into following PostScript syntax on a shared currentfile stream.
- `NewFlateReader(io.Reader)` exposes streaming zlib-wrapped DEFLATE decoding.
- Tests verify standalone decoding, ASCII85→Flate composition, preservation of following PostScript bytes, and nil-source rejection.

## Validation pending

```sh
go test ./filters -count=1 -timeout=60s
```

## Not yet implemented

No VM `filter` operator or object.File adapter exists yet. DecodeParms, raw-DEFLATE variants, filter-close ownership, image DataSource integration, procedure-internal currentfile, and real `eps/icons/outline/brand-parsinta.eps` conversion remain open. Strict hex-string lexing remains unchanged.
