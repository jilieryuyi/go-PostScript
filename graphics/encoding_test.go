package graphics

import "testing"

func TestStandardEncodingPrintableASCII(t *testing.T) {
 for code:=byte(32);code<=126;code++ {
  name,ok:=StandardEncodingGlyphName(code)
  if !ok||name=="" { t.Fatalf("glyph name for %d = %q, %v",code,name,ok) }
  got,found:=StandardEncodingCode(name)
  if !found||got!=code { t.Fatalf("reverse lookup %q = %d, %v; want %d",name,got,found,code) }
 }
}

func TestStandardEncodingExtendedGlyphs(t *testing.T) {
 tests:=[]struct{code byte;name string}{
  {161,"exclamdown"},{174,"fi"},{175,"fl"},{177,"endash"},{178,"dagger"},
  {188,"ellipsis"},{193,"grave"},{208,"emdash"},{225,"AE"},{234,"OE"},
  {241,"ae"},{245,"dotlessi"},{251,"germandbls"},
 }
 for _,tt:=range tests {
  name,ok:=StandardEncodingGlyphName(tt.code)
  if !ok||name!=tt.name { t.Errorf("code %d = %q, %v; want %q",tt.code,name,ok,tt.name) }
  code,ok:=StandardEncodingCode(tt.name)
  if !ok||code!=tt.code { t.Errorf("name %q = %d, %v; want %d",tt.name,code,ok,tt.code) }
 }
}

func TestStandardEncodingNotdefAndUnknownGlyph(t *testing.T) {
 for _,code:=range []byte{0,31,127,160,176,181,190,192,224,252,255} {
  if name,ok:=StandardEncodingGlyphName(code);ok||name!="" { t.Errorf("undefined code %d = %q, %v",code,name,ok) }
 }
 if _,ok:=StandardEncodingCode("Aacute");ok { t.Fatal("unexpected Aacute mapping") }
 if _,ok:=StandardEncodingCode("a");!ok { t.Fatal("missing lowercase a") }
}
