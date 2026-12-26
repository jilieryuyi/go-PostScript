# Increment 4428 — reject trailing bytes in PDF Flate streams

- **Status:** PARTIAL; production validation and regression test committed, execution pending.
- The user reports `go test ./... -json -timeout=300s` passes on the Increment 4427 base revision (`5d00f52876fe361febd33f13fa6dfde80dcea7df`).
- Updated the Flate decoder to retain the bounded compressed payload in a `bytes.Reader`. Because it implements `io.ByteReader`, the zlib reader can stop at the end of the first zlib member without consuming arbitrary trailing bytes. After fully reading and closing the decoder, validation now requires `compressed.Len() == 0`.
- This rejects both trailing garbage and additional concatenated zlib members inside a declared image/soft-mask stream payload instead of accepting a valid decoded prefix.
- Added a regression that appends one byte to the RGB image's compressed payload and updates the PDF `/Length` consistently; the PDF stream boundary is valid, but the Flate member must be rejected for leaving a byte unread.
- **Verification:** Full-suite pass is user-reported for the preceding revision. The new test and implementation have not been executed in this environment.
- **Next:** run focused PDF resource validation and the full suite. If green, extend the trailing-data regression to the soft-mask stream and audit zlib header/checksum and decoded sample-size constraints.
