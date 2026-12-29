## Current continuation — Increment 5427

- Read the latest root `debug.log`: Increment 5426's chunked mixed-source planar EPS regression passed across PNG, JPEG, SVG, and PDF checks (3.602s).
- Added `TestRenderEPSPlanarColorImageSubByteChunkedMixedSourcesAcrossBackends` for 1-bit 9×2, 2-bit 5×2, and 4-bit 3×2 planar images.
- For each bit depth, the procedure-backed component is tested in all three RGB channel positions. Its procedure yields one byte per invocation; the other two components are direct packed strings. The repeated-byte fixtures preserve each row's unused trailing bits and exercise accumulation across row boundaries.
- The test checks exact PNG and SVG embedded-PNG pixels, exact PDF DeviceRGB samples, and JPEG decoding/dimensions.
- Test commits: `9fa6d7775103a9a1799a721e18d32044d2537cc6` (initial test) and `448d897a50d74c5634c64975a5e3dd00ef2197d9` (packed-row fixture correction).
- **Status: SUB-BYTE CHUNKED MIXED-SOURCE REGRESSION COMMITTED / LOCAL VALIDATION PENDING.** No local result for Increment 5427 is available yet.
- **Next:** run the focused sub-byte chunked mixed-source regression. Diagnose any mismatch before changing production code.
