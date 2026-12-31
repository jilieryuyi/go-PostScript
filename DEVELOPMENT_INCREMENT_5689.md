# Increment 5689 — discard incomplete five-colorant 12-bit rows

## Change

Extended the five-colorant 12-bit multi-row graphics regression to a three-row image whose source ends one byte into the third row. The first two complete rows contain 60-bit samples padded to eight bytes each; the partial third row must remain fully transparent.

The test checks both row alignment and EOF behavior in the same descriptor-defined five-channel path, including exactly two TintTransform calls for the two complete pixels.

## Validation

Pending local execution:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNFiveColorant12BitRowsKeepPadding$' -count=1 -timeout=60s
```

The preceding Increment 5688 three-test focused command passed locally according to the latest supplied root `debug.log` (`graphics 2.970s`, exit 0). The modified EOF assertion has not yet been run.
