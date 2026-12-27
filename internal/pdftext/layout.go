package pdftext

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/digitorus/pdf"
)

// LayoutExtractor names the position-grouped PDF text representation rules.
const LayoutExtractor = "nemalo.pdf.layout/1"

const (
	maxLayoutSpans = 200_000
	maxLayoutGaps  = 10000
)

type matrix [6]float64

var identityMatrix = matrix{1, 0, 0, 1, 0, 0}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func mulMatrix(a, b matrix) matrix {
	m := matrix{
		a[0]*b[0] + a[1]*b[2],
		a[0]*b[1] + a[1]*b[3],
		a[2]*b[0] + a[3]*b[2],
		a[2]*b[1] + a[3]*b[3],
		a[4]*b[0] + a[5]*b[2] + b[4],
		a[4]*b[1] + a[5]*b[3] + b[5],
	}
	for _, v := range m {
		if !finite(v) {
			return identityMatrix
		}
	}
	return m
}

type layoutGState struct {
	ctm       matrix
	font      *font
	fontSize  float64
	charSpace float64
	wordSpace float64
	hScale    float64
	leading   float64
	rise      float64
}

type layoutSpan struct {
	text       string
	x0, x1     float64
	y          float64
	fontSize   float64
	spaceWidth float64
	seq        int
}

type layoutGap struct {
	afterSeq int
	gap      Gap
}

type layoutCollector struct {
	page      *Page
	spans     []layoutSpan
	gaps      []layoutGap
	seq       int
	lastSeq   int
	textBytes int

	gs    layoutGState
	stack []layoutGState
	tm    matrix
	tlm   matrix
}

// ExtractLayout reads data as a PDF and groups positioned glyphs into lines
// and paragraphs in top-to-bottom, left-to-right reading order per page.
func ExtractLayout(ctx context.Context, data []byte, limits Limits) (doc Document, err error) {
	defer func() {
		if e := recover(); e != nil {
			doc, err = Document{}, fmt.Errorf("%w: %v", ErrMalformed, e)
		}
	}()
	r, src, err := open(ctx, data)
	if err != nil {
		return doc, err
	}
	doc = Document{Version: r.PDFVersion, Pages: []Page{}, Findings: []string{}}
	x := newExtractor(ctx, limits, src)
	x.collectLayout = true
	root := r.Trailer().Key("Root")
	if root.Kind() != pdf.Dict {
		return doc, fmt.Errorf("%w: no document catalog", ErrMalformed)
	}
	leaves, err := x.pageTree(root.Key("Pages"))
	if err != nil {
		return doc, err
	}
	labels, declared, labelFindings := pageLabels(root.Key("PageLabels"), len(leaves))
	doc.LabelsDeclared = declared
	doc.Findings = append(doc.Findings, labelFindings...)
	doc.Findings = append(doc.Findings, x.findings...)
	for i, leaf := range leaves {
		if err := ctx.Err(); err != nil {
			return doc, err
		}
		p := Page{Index: i, Label: labels[i], Gaps: []Gap{}}
		if err := x.pageLayout(leaf, &p); err != nil {
			return doc, err
		}
		doc.Pages = append(doc.Pages, p)
	}
	if src.err != nil {
		return doc, ErrBudget
	}
	return doc, nil
}

func (x *extractor) pageLayout(l leaf, p *Page) error {
	contents := l.page.Key("Contents")
	var streams []pdf.Value
	switch contents.Kind() {
	case pdf.Stream:
		streams = []pdf.Value{contents}
	case pdf.Array:
		for i := 0; i < contents.Len() && i < 10000; i++ {
			streams = append(streams, contents.Index(i))
		}
	case pdf.Null:
	default:
		p.Gaps = append(p.Gaps, Gap{Kind: "unreadable_content", Detail: "page contents are not a stream"})
	}
	var all []byte
	for _, s := range streams {
		data, err := x.stream(s)
		if errors.Is(err, ErrBudget) || x.ctx.Err() != nil {
			return firstErr(x.ctx.Err(), ErrBudget)
		}
		if err != nil {
			x.gap(p, Gap{Kind: "unreadable_content", Detail: "a content stream could not be decoded"}, 0)
			continue
		}
		all = append(append(all, data...), '\n')
	}
	lc := &layoutCollector{
		page:    p,
		lastSeq: -1,
		gs: layoutGState{
			ctm:    identityMatrix,
			hScale: 100,
		},
		tm:  identityMatrix,
		tlm: identityMatrix,
	}
	if err := x.interpretLayout(all, l.resources, lc, 0, map[pdf.Ptr]bool{}); err != nil {
		return err
	}
	text, spanEnd, overBudget := assembleLayoutText(x.ctx, lc.spans, x.limits.PageTextBytes)
	if overBudget || len(text) > x.limits.PageTextBytes {
		if err := x.ctx.Err(); err != nil {
			return err
		}
		return ErrBudget
	}
	p.Text = text
	for _, lg := range lc.gaps {
		off := 0
		if lg.afterSeq >= 0 {
			if pos, ok := spanEnd[lg.afterSeq]; ok {
				off = min(pos, len(p.Text))
			}
		}
		x.gap(p, lg.gap, off)
	}
	for i := range p.Gaps {
		p.Gaps[i].Offset = min(p.Gaps[i].Offset, len(p.Text))
	}
	if strings.TrimSpace(p.Text) == "" && p.Images > 0 {
		x.gap(p, Gap{Kind: "no_text_layer", Detail: "the page draws images and no extractable text; it may be scanned"}, 0)
	} else {
		for _, g := range assessPageQuality(p.Text, true) {
			x.gap(p, g, 0)
		}
	}
	if x.textBytes += len(p.Text); x.textBytes > x.limits.TextBytes {
		return ErrBudget
	}
	return nil
}

func (lc *layoutCollector) addGap(g Gap) {
	if len(lc.gaps) < maxLayoutGaps {
		lc.gaps = append(lc.gaps, layoutGap{afterSeq: lc.lastSeq, gap: g})
	}
}

func (x *extractor) interpretLayout(data []byte, resources pdf.Value, lc *layoutCollector, depth int, active map[pdf.Ptr]bool) error {
	l := &lexer{data: data}
	var operands []token
	arrayDepth := 0
	var array []token
	for {
		if x.operators++; x.operators > x.limits.Operators {
			return ErrBudget
		}
		if x.operators%4096 == 0 {
			if err := x.ctx.Err(); err != nil {
				return err
			}
		}
		t, err := l.next()
		if err != nil {
			operands = operands[:0]
			continue
		}
		switch t.kind {
		case tokEOF:
			return nil
		case tokArrayStart:
			if arrayDepth++; arrayDepth == 1 {
				array = array[:0]
			}
			continue
		case tokArrayEnd:
			if arrayDepth > 0 {
				arrayDepth--
				if arrayDepth == 0 && len(operands) < 64 {
					operands = append(operands, token{kind: tokArrayStart})
				}
			}
			continue
		case tokDictStart, tokDictEnd:
			continue
		case tokOperator:
		default:
			if arrayDepth > 0 {
				if len(array) < 65536 {
					array = append(array, t)
				}
			} else if len(operands) < 64 {
				operands = append(operands, t)
			}
			continue
		}
		if arrayDepth > 0 {
			continue
		}
		x.layoutOperator(t.text, operands, array, resources, lc, depth, active, l)
		if err := x.ctx.Err(); err != nil {
			return err
		}
		if x.limitErr != nil {
			return x.limitErr
		}
		operands, array = operands[:0], array[:0]
	}
}

func readMatrixNums(ops []token, offset int) (matrix, bool) {
	if offset < 0 || offset+6 > len(ops) {
		return identityMatrix, false
	}
	var m matrix
	for i := 0; i < 6; i++ {
		v, ok := num(ops, offset+i)
		if !ok || !finite(v) {
			return identityMatrix, false
		}
		m[i] = v
	}
	return m, true
}

func (x *extractor) layoutOperator(op string, ops, array []token, resources pdf.Value, lc *layoutCollector, depth int, active map[pdf.Ptr]bool, l *lexer) {
	p := lc.page
	switch op {
	case "q":
		if len(lc.stack) < 64 {
			lc.stack = append(lc.stack, lc.gs)
		}
	case "Q":
		if n := len(lc.stack); n > 0 {
			lc.gs, lc.stack = lc.stack[n-1], lc.stack[:n-1]
		}
	case "cm":
		if m, ok := readMatrixNums(ops, len(ops)-6); ok {
			lc.gs.ctm = mulMatrix(m, lc.gs.ctm)
		}
	case "BT":
		lc.tm = identityMatrix
		lc.tlm = identityMatrix
	case "ET":
	case "Tf":
		lc.gs.font = x.font(resources, lastName(ops))
		if fs, ok := num(ops, len(ops)-1); ok && finite(fs) {
			lc.gs.fontSize = fs
		}
	case "Tc":
		if v, ok := num(ops, len(ops)-1); ok && finite(v) {
			lc.gs.charSpace = v
		}
	case "Tw":
		if v, ok := num(ops, len(ops)-1); ok && finite(v) {
			lc.gs.wordSpace = v
		}
	case "Tz":
		if v, ok := num(ops, len(ops)-1); ok && finite(v) && v > 0 {
			lc.gs.hScale = v
		}
	case "TL":
		if v, ok := num(ops, len(ops)-1); ok && finite(v) {
			lc.gs.leading = v
		}
	case "Ts":
		if v, ok := num(ops, len(ops)-1); ok && finite(v) {
			lc.gs.rise = v
		}
	case "Td":
		if tx, ok1 := num(ops, len(ops)-2); ok1 && finite(tx) {
			if ty, ok2 := num(ops, len(ops)-1); ok2 && finite(ty) {
				lc.tlm = mulMatrix(matrix{1, 0, 0, 1, tx, ty}, lc.tlm)
				lc.tm = lc.tlm
			}
		}
	case "TD":
		if tx, ok1 := num(ops, len(ops)-2); ok1 && finite(tx) {
			if ty, ok2 := num(ops, len(ops)-1); ok2 && finite(ty) {
				lc.gs.leading = -ty
				lc.tlm = mulMatrix(matrix{1, 0, 0, 1, tx, ty}, lc.tlm)
				lc.tm = lc.tlm
			}
		}
	case "Tm":
		if m, ok := readMatrixNums(ops, len(ops)-6); ok {
			lc.tlm = m
			lc.tm = m
		}
	case "T*":
		lc.tlm = mulMatrix(matrix{1, 0, 0, 1, 0, -lc.gs.leading}, lc.tlm)
		lc.tm = lc.tlm
	case "Tj":
		if s, ok := lastString(ops); ok {
			x.showLayout(lc, s)
		}
	case "'":
		lc.tlm = mulMatrix(matrix{1, 0, 0, 1, 0, -lc.gs.leading}, lc.tlm)
		lc.tm = lc.tlm
		if s, ok := lastString(ops); ok {
			x.showLayout(lc, s)
		}
	case "\"":
		if aw, ok := num(ops, len(ops)-3); ok && finite(aw) {
			lc.gs.wordSpace = aw
		}
		if ac, ok := num(ops, len(ops)-2); ok && finite(ac) {
			lc.gs.charSpace = ac
		}
		lc.tlm = mulMatrix(matrix{1, 0, 0, 1, 0, -lc.gs.leading}, lc.tlm)
		lc.tm = lc.tlm
		if s, ok := lastString(ops); ok {
			x.showLayout(lc, s)
		}
	case "TJ":
		if len(ops) == 0 || ops[len(ops)-1].kind != tokArrayStart {
			return
		}
		for _, item := range array {
			switch item.kind {
			case tokString:
				x.showLayout(lc, item.text)
			case tokNumber:
				if finite(item.num) && lc.gs.fontSize != 0 {
					scale := lc.gs.hScale / 100.0
					if scale <= 0 {
						scale = 1
					}
					dx := (-item.num / 1000.0) * lc.gs.fontSize * scale
					if finite(dx) {
						lc.tm = mulMatrix(matrix{1, 0, 0, 1, dx, 0}, lc.tm)
					}
				}
			}
			if x.limitErr != nil {
				return
			}
		}
	case "Do":
		x.drawLayout(lastName(ops), resources, lc, depth, active)
	case "BI":
		for {
			t, err := l.next()
			if err != nil || t.kind == tokEOF {
				break
			}
			if t.kind == tokOperator && t.text == "ID" {
				l.skipInlineImage()
				break
			}
		}
		p.Images++
		lc.addGap(Gap{Kind: "image", Detail: "inline image"})
	}
}

func (x *extractor) showLayout(lc *layoutCollector, s string) {
	if lc.gs.font == nil {
		lc.addGap(Gap{Kind: "unmapped_text", Detail: "no font selected", Count: max(1, len(s))})
		return
	}
	budget := x.limits.Operators - x.operators
	textBudget := min(x.limits.PageTextBytes-lc.textBytes, x.limits.TextBytes-(x.textBytes+lc.textBytes))
	text, missing, cost, ok := lc.gs.font.decode(x.ctx, s, budget, textBudget)
	if x.operators += cost; !ok {
		x.limitErr = firstErr(x.ctx.Err(), ErrBudget)
		return
	}
	if lc.textBytes += len(text); lc.textBytes > x.limits.PageTextBytes || x.textBytes+lc.textBytes > x.limits.TextBytes {
		x.limitErr = ErrBudget
		return
	}
	fs := lc.gs.fontSize
	if fs == 0 {
		fs = 12
	}
	trm := mulMatrix(matrix{1, 0, 0, 1, 0, lc.gs.rise}, mulMatrix(lc.tm, lc.gs.ctm))
	advText := lc.gs.font.widthInTextSpace(s, fs, lc.gs.charSpace, lc.gs.wordSpace, lc.gs.hScale)
	spaceText := lc.gs.font.effectiveSpaceWidth(fs, lc.gs.charSpace, lc.gs.wordSpace, lc.gs.hScale)

	horizFactor := math.Hypot(trm[0], trm[1])
	if !finite(horizFactor) || horizFactor == 0 {
		horizFactor = 1
	}
	vertFactor := math.Hypot(trm[2], trm[3])
	if !finite(vertFactor) || vertFactor == 0 {
		vertFactor = horizFactor
	}
	effFS := math.Abs(fs) * vertFactor
	if effFS < 1 {
		effFS = math.Abs(fs) * horizFactor
	}
	if effFS < 1 {
		effFS = 10
	}
	x0 := trm[4]
	y := trm[5]
	advPage := math.Abs(advText) * horizFactor
	spacePage := math.Abs(spaceText) * horizFactor
	if !finite(effFS) || !finite(spacePage) {
		return
	}
	if spacePage < 1 {
		spacePage = 0.28 * effFS
	}

	if len(text) > 0 && finite(x0) && finite(y) && finite(advPage) && finite(x0+advPage) {
		if len(lc.spans) >= maxLayoutSpans {
			x.limitErr = ErrBudget
			return
		}
		seq := lc.seq
		lc.seq++
		lc.lastSeq = seq
		lc.spans = append(lc.spans, layoutSpan{
			text:       text,
			x0:         x0,
			x1:         x0 + advPage,
			y:          y,
			fontSize:   effFS,
			spaceWidth: spacePage,
			seq:        seq,
		})
	}
	if missing > 0 {
		reason := lc.gs.font.reason
		if reason == "" {
			reason = "codes without a Unicode mapping"
		}
		lc.addGap(Gap{Kind: "unmapped_text", Detail: lc.gs.font.name + ": " + reason, Count: missing})
	}
	if finite(advText) {
		lc.tm = mulMatrix(matrix{1, 0, 0, 1, advText, 0}, lc.tm)
	}
}

func (x *extractor) drawLayout(name string, resources pdf.Value, lc *layoutCollector, depth int, active map[pdf.Ptr]bool) {
	p := lc.page
	obj := resources.Key("XObject").Key(name)
	switch obj.Key("Subtype").Name() {
	case "Image":
		p.Images++
		lc.addGap(Gap{Kind: "image", Detail: name})
	case "Form":
		ptr := obj.GetPtr()
		if depth+1 > x.limits.FormDepth || active[ptr] {
			lc.addGap(Gap{Kind: "form_not_read", Detail: name + ": nested too deeply or drawn within itself"})
			return
		}
		data, err := x.stream(obj)
		if errors.Is(err, ErrBudget) {
			x.limitErr = ErrBudget
			return
		}
		if err != nil {
			lc.addGap(Gap{Kind: "unreadable_content", Detail: name + ": form could not be decoded"})
			return
		}
		formResources := resources
		if r := obj.Key("Resources"); r.Kind() == pdf.Dict {
			formResources = r
		}
		formMatrix := identityMatrix
		if mv := obj.Key("Matrix"); mv.Kind() == pdf.Array && mv.Len() == 6 {
			var parsed matrix
			valid := true
			for i := 0; i < 6; i++ {
				elem := mv.Index(i)
				if elem.Kind() != pdf.Integer && elem.Kind() != pdf.Real {
					valid = false
					break
				}
				v := elem.Float64()
				if !finite(v) {
					valid = false
					break
				}
				parsed[i] = v
			}
			if valid {
				formMatrix = parsed
			}
		}
		active[ptr] = true
		savedGS := lc.gs
		savedStack := slices.Clone(lc.stack)
		lc.gs.ctm = mulMatrix(formMatrix, lc.gs.ctm)
		if err := x.interpretLayout(data, formResources, lc, depth+1, active); err != nil {
			x.limitErr = err
		}
		lc.gs = savedGS
		lc.stack = savedStack
		delete(active, ptr)
	default:
		if name != "" {
			lc.addGap(Gap{Kind: "unreadable_content", Detail: name + ": not an image or form"})
		}
	}
}

type layoutLine struct {
	y        float64
	fontSize float64
	spans    []layoutSpan
}

func assembleLayoutText(ctx context.Context, spans []layoutSpan, pageLimit int) (string, map[int]int, bool) {
	spanEnd := map[int]int{}
	if len(spans) == 0 {
		return "", spanEnd, false
	}
	sorted := slices.Clone(spans)
	// Sort with strict weak ordering: descending Y, then ascending X, then stream sequence.
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].y != sorted[j].y {
			return sorted[i].y > sorted[j].y
		}
		if sorted[i].x0 != sorted[j].x0 {
			return sorted[i].x0 < sorted[j].x0
		}
		return sorted[i].seq < sorted[j].seq
	})

	var lines []layoutLine
	for _, sp := range sorted {
		if len(lines) == 0 {
			lines = append(lines, layoutLine{y: sp.y, fontSize: sp.fontSize, spans: []layoutSpan{sp}})
			continue
		}
		last := &lines[len(lines)-1]
		tol := 0.45 * max(1.0, min(sp.fontSize, last.fontSize))
		if math.Abs(sp.y-last.y) <= tol {
			last.spans = append(last.spans, sp)
			if strings.TrimSpace(sp.text) != "" && sp.fontSize > last.fontSize {
				last.fontSize = sp.fontSize
			}
		} else {
			lines = append(lines, layoutLine{y: sp.y, fontSize: sp.fontSize, spans: []layoutSpan{sp}})
		}
	}

	// Sort spans left-to-right within each line.
	for i := range lines {
		sort.Slice(lines[i].spans, func(a, b int) bool {
			sa, sb := lines[i].spans[a], lines[i].spans[b]
			if sa.x0 != sb.x0 {
				return sa.x0 < sb.x0
			}
			return sa.seq < sb.seq
		})
	}

	// Estimate normal line spacing (median positive drop) to detect paragraph breaks.
	var drops []float64
	for i := 1; i < len(lines); i++ {
		d := lines[i-1].y - lines[i].y
		if d > 0.5*min(lines[i-1].fontSize, lines[i].fontSize) {
			drops = append(drops, d)
		}
	}
	medDrop := 0.0
	if len(drops) > 0 {
		sort.Float64s(drops)
		medDrop = drops[len(drops)/2]
	}

	var out strings.Builder
	var lineBuf strings.Builder
	type spanPos struct {
		seq int
		end int
	}
	var linePositions []spanPos
	for li, line := range lines {
		if ctx != nil && ctx.Err() != nil {
			return "", spanEnd, true
		}
		if li > 0 {
			drop := lines[li-1].y - line.y
			fs := max(1.0, max(lines[li-1].fontSize, line.fontSize))
			if medDrop > 0 && drop > 1.55*medDrop && drop > 1.35*fs {
				out.WriteString("\n\n")
			} else {
				out.WriteByte('\n')
			}
		}
		lineStart := out.Len()
		lineBuf.Reset()
		linePositions = linePositions[:0]
		var prev *layoutSpan
		for si := range line.spans {
			sp := &line.spans[si]
			if strings.TrimSpace(sp.text) == "" {
				linePositions = append(linePositions, spanPos{seq: sp.seq, end: lineBuf.Len()})
				continue
			}
			piece := sp.text
			if prev != nil {
				gap := sp.x0 - prev.x1
				effSpace := max(1.0, min(prev.spaceWidth, sp.spaceWidth))
				hasPrevSpace := lineBuf.Len() > 0 && lineBuf.String()[lineBuf.Len()-1] == ' '
				hasCurLeadingSpace := len(piece) > 0 && piece[0] == ' '
				if hasPrevSpace || hasCurLeadingSpace {
					if hasPrevSpace && hasCurLeadingSpace {
						piece = strings.TrimLeft(piece, " ")
					}
				} else if gap >= 0.40*effSpace {
					lineBuf.WriteByte(' ')
				}
			} else {
				piece = strings.TrimLeft(piece, " ")
			}
			// Collapse accidental multi-spaces inside a single broken span when joining.
			piece = collapseMultiSpaces(piece)
			if lineStart+lineBuf.Len()+len(piece) > pageLimit {
				return "", spanEnd, true
			}
			lineBuf.WriteString(piece)
			linePositions = append(linePositions, spanPos{seq: sp.seq, end: lineBuf.Len()})
			prev = sp
		}
		trimmed := strings.TrimRight(lineBuf.String(), " ")
		if lineStart+len(trimmed) > pageLimit {
			return "", spanEnd, true
		}
		out.WriteString(trimmed)
		for _, pos := range linePositions {
			spanEnd[pos.seq] = lineStart + min(pos.end, len(trimmed))
		}
	}
	res := strings.TrimRight(out.String(), " \n")
	if len(res) > pageLimit {
		return "", spanEnd, true
	}
	return res, spanEnd, false
}

func collapseMultiSpaces(s string) string {
	if !strings.Contains(s, "  ") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	prevSpace := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ' ' {
			if prevSpace {
				continue
			}
			prevSpace = true
		} else {
			prevSpace = false
		}
		b.WriteByte(c)
	}
	return b.String()
}
