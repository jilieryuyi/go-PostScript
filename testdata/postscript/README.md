# PostScript corpus fixtures

## doretree.ps

- Original source: https://raw.githubusercontent.com/kangear/ghostscript/master/examples/doretree.ps
- Original author: Jesse Don Hickson III.
- Rights: the file itself states that the author places it in the public domain on 23 February 2000.
- Independent provenance reference: Ghostscript's example-file documentation identifies `doretree.ps` as public domain: https://sources.debian.org/data/main/g/ghostscript/9.27~dfsg-2%2Bdeb10u5/doc/Psfiles.htm
- The fixture is preserved as supplied; it is used only as a parser regression corpus, not as a rendering golden file.

Do not infer the same rights for other Ghostscript examples. The broader Ghostscript distribution is separately licensed; each added fixture requires its own provenance and rights review.


## lcd_binary.ps

- Original source: Thomas W., “Emulate a 7-segment display”, PostScript answer on Code Golf Stack Exchange: https://codegolf.stackexchange.com/questions/9266/emulate-a-7-segment-display/9278
- Original downloadable asset: https://www.mediafire.com/file/vs6te3yueiig2r1/lcd_binary.ps (the listing reports 52 bytes; uploaded 2012-12-27).
- Byte provenance: the fixture is reconstructed byte-for-byte from the complete 52-byte `hexdump -C lcd_binary.ps` published in the answer. The external download could not be independently retrieved in this environment; matching file size is corroborating metadata, not a binary comparison.
- Content: mixed ASCII PostScript and eight executable system-name binary tokens beginning with `0x92`; the PLRM indices resolve to `forall`, `not`, `and`, `setgray`, `moveto`, `lineto`, `stroke`, and `forall`.
- Attribution/license: the Stack Exchange answer is user-contributed content. The Stack Exchange licensing help identifies contributions from 2011-04-08 through 2018-05-02 as CC BY-SA 3.0: https://stackapps.com/help/licensing. This fixture is included with that attribution and license notice; this does not assert that the rest of this repository is under CC BY-SA.
- No modifications were made to the byte sequence represented by the published hexdump.


## test-simple.eps

- Original source: https://raw.githubusercontent.com/texlive/texlive-source/41c7068aea2af2c2684fe08c6d48722a94589e91/extra/epstopdf/test-simple.eps
- Upstream: `texlive/texlive-source`, pinned commit `41c7068aea2af2c2684fe08c6d48722a94589e91`, path `extra/epstopdf/test-simple.eps`.
- Upstream blob SHA: `10a06d16543b3f94677b838947a99554b391cb0e`; source size: 183 bytes.
- Author/rights: Karl Berry; the file itself states “This file is public domain.” The upstream epstopdf README also identifies its test files as public domain. See https://ctan.org/texarchive/tex-archive/support/epstopdf?lang=en and the pinned upstream README.
- Content: compact EPSF-3.0 document with DSC BoundingBox, Creator and Title comments, plus gsave/moveto/lineto/stroke/grestore source.
- Preserved byte-for-byte from the pinned upstream raw URL. Used as a real EPS parser corpus input, not a rendering golden file.
