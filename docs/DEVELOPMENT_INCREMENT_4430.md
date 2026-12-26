# Increment 4430 — isolate PDF object mutation fixtures

- **Status:** PARTIAL; test-fixture correction committed, execution pending.
- The user reports one failure on base revision `c610e2963364f56024a1d50a264ad7762cab670a`: the RGB trailing-data regression could not find its object 7 mutation target.
- Root cause: the original object 7 dictionary includes `/SMask 8 0 R`, but the mutation's expected string omitted that entry. The test failed before invoking PDF validation.
- Changed the fixture mutation helper to replace bytes only inside the requested indirect object's xref-derived byte extent, rather than searching the entire serialized PDF. The helper rebuilds the document and adjusts subsequent object offsets by the exact object-size delta.
- Corrected the RGB mutation's expected and replacement strings to preserve `/SMask 8 0 R`, ensuring the case continues to exercise a valid image/soft-mask relationship and fails specifically because the Flate payload has a trailing byte.
- The same object-scoped helper is used by the soft-mask regression, preventing accidental matches against another object's binary stream.
- **Verification:** The reported failure is explained by the fixture mismatch. Tests were not run in this environment; rerun the focused test and full suite on the new HEAD.
- **Next:** confirm both RGB and soft-mask trailing-data cases reach the decoder and are rejected for unconsumed compressed bytes.
