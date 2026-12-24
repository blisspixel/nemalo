package pdftext

import "testing"

func TestParseCMapArrayRangeContinuesAfterClosingBracket(t *testing.T) {
	raw := []byte(`
/CIDInit /ProcSet findresource begin
1 begincodespacerange
<0000> <FFFF>
endcodespacerange
2 beginbfrange
<0001> <0002> [<0041> <0042>]
<0003> <0004> <0043>
endbfrange
end
`)
	m := parseCMap(raw)
	if m == nil {
		t.Fatal("parseCMap returned nil")
	}
	want := map[uint32]string{1: "A", 2: "B", 3: "C", 4: "D"}
	for code, wantText := range want {
		got, ok, _ := m.lookup(code, 2)
		if !ok || got != wantText {
			t.Fatalf("lookup(0x%04x) = (%q, %v), want (%q, true)", code, got, ok, wantText)
		}
	}
}
