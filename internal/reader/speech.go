package reader

import "strings"

// MaxUtteranceBytes caps word accumulation inside one Utterance below the
// speech driver's 4096-byte bound so long unpunctuated blocks split cleanly
// across consecutive utterances instead of truncating and skipping text.
const MaxUtteranceBytes = 3800

// Utterance is one contiguous spoken unit bound to exact source coordinates.
// Word utterances align to sentence/block boundaries; headings and extraction
// gaps are emitted as distinct utterances so omitted material is announced
// explicitly rather than silently skipped.
type Utterance struct {
	StartItem int      `json:"start_item"`
	EndItem   int      `json:"end_item"`
	Start     Position `json:"start"`
	End       Position `json:"end"`
	Kind      Kind     `json:"kind"`
	Text      string   `json:"text"`
}

// UtteranceAt returns the spoken utterance containing item index i, or false
// when no displayable item exists at or after i.
func (d *Doc) UtteranceAt(i int) (Utterance, bool) {
	if d == nil || len(d.Items) == 0 {
		return Utterance{}, false
	}
	if i < 0 {
		i = 0
	}
	if i >= len(d.Items) {
		return Utterance{}, false
	}
	cur := d.NextWord(i)
	if cur >= len(d.Items) {
		return Utterance{}, false
	}
	start := d.SentenceStart(cur)
	if start >= len(d.Items) {
		return Utterance{}, false
	}
	first := d.Items[start]
	switch first.Kind {
	case Heading:
		next := d.NextWord(start + 1)
		return Utterance{
			StartItem: start,
			EndItem:   next,
			Start:     first.Pos,
			End:       first.Pos,
			Kind:      Heading,
			Text:      strings.TrimSpace(first.Text),
		}, true
	case Gap:
		next := d.NextWord(start + 1)
		inner := strings.TrimSpace(strings.Trim(first.Text, "[]"))
		spoken := "Omitted content."
		if inner != "" {
			spoken = "Omitted content: " + inner
		}
		return Utterance{
			StartItem: start,
			EndItem:   next,
			Start:     first.Pos,
			End:       first.Pos,
			Kind:      Gap,
			Text:      spoken,
		}, true
	}

	next := min(d.NextSentence(start), len(d.Items))
	sliceStart := start
	for sliceStart < next {
		var b strings.Builder
		startPos := d.Items[sliceStart].Pos
		endPos := startPos
		lastItem := sliceStart
		brokeEarly := false
		for j := sliceStart; j < next; j++ {
			it := d.Items[j]
			if it.Kind != Word {
				continue
			}
			sep := 0
			if b.Len() > 0 && !it.Join {
				sep = 1
			}
			if b.Len() > 0 && b.Len()+sep+len(it.Text) > MaxUtteranceBytes {
				brokeEarly = true
				break
			}
			if sep > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(it.Text)
			endPos = it.Pos
			lastItem = j
		}
		sliceEnd := next
		if brokeEarly {
			sliceEnd = lastItem + 1
		}
		if cur < sliceEnd || !brokeEarly {
			text := strings.TrimSpace(b.String())
			if text == "" {
				return Utterance{}, false
			}
			return Utterance{
				StartItem: sliceStart,
				EndItem:   max(sliceEnd, lastItem+1),
				Start:     startPos,
				End:       endPos,
				Kind:      Word,
				Text:      text,
			}, true
		}
		sliceStart = d.NextWord(sliceEnd)
	}
	return Utterance{}, false
}

// Utterances returns up to limit consecutive spoken utterances starting from
// item index fromItem.
func (d *Doc) Utterances(fromItem, limit int) []Utterance {
	if d == nil || limit <= 0 {
		return nil
	}
	var out []Utterance
	cur := d.NextWord(max(0, fromItem))
	for cur < len(d.Items) && len(out) < limit {
		u, ok := d.UtteranceAt(cur)
		if !ok {
			break
		}
		out = append(out, u)
		if u.EndItem <= cur {
			break
		}
		cur = d.NextWord(u.EndItem)
	}
	return out
}
