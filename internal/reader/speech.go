package reader

import "strings"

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

	next := d.NextSentence(start)
	var b strings.Builder
	endPos := first.Pos
	lastItem := start
	for j := start; j < next && j < len(d.Items); j++ {
		it := d.Items[j]
		if it.Kind != Word {
			continue
		}
		if b.Len() > 0 && !it.Join {
			b.WriteByte(' ')
		}
		b.WriteString(it.Text)
		endPos = it.Pos
		lastItem = j
	}
	text := strings.TrimSpace(b.String())
	if text == "" {
		return Utterance{}, false
	}
	return Utterance{
		StartItem: start,
		EndItem:   max(next, lastItem+1),
		Start:     first.Pos,
		End:       endPos,
		Kind:      Word,
		Text:      text,
	}, true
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
