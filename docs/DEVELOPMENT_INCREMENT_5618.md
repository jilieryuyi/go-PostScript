# Increment 5618 — truncated chunky 12-bit ImageType 1 rows

- Extended `TestRenderEPSPackedProcedureImageTruncationAcrossBackends` with a DeviceRGB ImageType 1 12-bit case.
- The procedure supplies one complete 5-byte RGB scanline (`fff0000000`) followed by a one-byte fragment of the next scanline and then EOF.
- The test checks that the complete red row is retained and the incomplete trailing row remains transparent in PNG/SVG and the PDF soft mask; JPEG uses its configured white background.
- This specifically exercises 12-bit chunky ImageType 1 partial-row handling, distinct from complete-row 12-bit padding tests and existing 1/2/4/8-bit truncation cases.
- Increment 5616 and 5617 reverse-Decode tests remain pending because the current root `debug.log` does not contain their test command.
- The new 12-bit truncation case is implemented but not locally validated.
- Focused validation command:

```sh
go test ./render -run '^TestRenderEPSPackedProcedureImageTruncationAcrossBackends$' -count=1 -timeout=120s
```
