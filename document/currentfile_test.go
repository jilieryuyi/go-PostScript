package document

import "testing"

func TestProgramStreamCurrentFileSharesParserCursor(t *testing.T) {
	stream := NewProgramStream([]byte("/before RAW /after"))
	if _, ok, err := stream.NextProgram(); err != nil || !ok {
		t.Fatalf("NextProgram = (%v, %v), want (true, nil)", ok, err)
	}
	first, err := stream.CurrentFile()
	if err != nil {
		t.Fatal(err)
	}
	second, err := stream.CurrentFile()
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("CurrentFile returned different runtime file objects")
	}
	raw := make([]byte, len(" RAW "))
	n, err := first.Read(raw)
	if err != nil || n != len(raw) || string(raw) != " RAW " {
		t.Fatalf("CurrentFile.Read = (%q, %d, %v), want %q", raw[:n], n, err, " RAW ")
	}
	next, ok, err := stream.NextProgram()
	if err != nil || !ok || next.Objects[0].Value != "after" {
		t.Fatalf("NextProgram after CurrentFile read = (%#v, %v, %v)", next, ok, err)
	}
}
