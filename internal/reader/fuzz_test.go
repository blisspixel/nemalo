package reader

import (
	"testing"
	"unicode/utf8"

	"github.com/blisspixel/nemalo/internal/content"
)

func FuzzFocusAndUtterances(f *testing.F) {
	f.Add("typography", "Dr. Alice reads calmly.\n\nNext sentence follows!", 250)
	f.Add("日本語テスト", "第一段落です。第二文です！", 300)
	f.Add("e\u0301cole", "Simple\tword-join... and\nbreaks.", 100)
	f.Add("", "", 1000)

	f.Fuzz(func(t *testing.T, word, body string, rate int) {
		if len(word) > 4096 || len(body) > 16384 {
			return
		}
		before, focus, after := Focus(word)
		if before+focus+after != word {
			t.Fatalf("Focus(%q) = (%q, %q, %q), does not reconstruct input", word, before, focus, after)
		}

		clamped := AdjustRate(rate, 0)
		if clamped < MinRate || clamped > MaxRate {
			t.Fatalf("AdjustRate(%d, 0) = %d out of [%d, %d]", rate, clamped, MinRate, MaxRate)
		}

		if !utf8.ValidString(body) {
			return
		}
		doc := New("epub-text/2", []content.Unit{{Index: 0}})
		chunk := content.Result{
			SchemaVersion:  1,
			Representation: "epub-text/2",
			Text:           body,
			EndOfUnit:      true,
			Locator: &content.Locator{
				Unit:       0,
				Start:      0,
				End:        len(body),
				OffsetUnit: "utf8_bytes",
			},
		}
		if err := doc.Append(chunk); err != nil {
			t.Fatalf("Doc.Append failed on valid UTF-8 chunk: %v", err)
		}
		doc.Finish()

		for i, it := range doc.Items {
			d := Dwell(it, clamped)
			if d <= 0 {
				t.Fatalf("Dwell(item %d) = %v <= 0", i, d)
			}
			rd := RampDwell(it, clamped, i%6)
			if rd <= 0 {
				t.Fatalf("RampDwell(item %d) = %v <= 0", i, rd)
			}
		}

		utts := doc.Utterances(0, 64)
		for i, u := range utts {
			if u.StartItem < 0 || u.EndItem <= u.StartItem || u.EndItem > len(doc.Items) {
				t.Fatalf("utterance %d has invalid item span [%d, %d) for %d items", i, u.StartItem, u.EndItem, len(doc.Items))
			}
			if i > 0 && u.StartItem < utts[i-1].StartItem {
				t.Fatalf("utterances not monotonic: %d < %d", u.StartItem, utts[i-1].StartItem)
			}
		}
	})
}
