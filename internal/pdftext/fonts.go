package pdftext

import (
	"context"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/digitorus/pdf"
)

// A code that a font cannot map to Unicode is reported, never guessed.
const unmapped = rune(-1)

// winAnsi is WinAnsiEncoding (ISO 32000-1, Annex D): Windows code page 1252.
// Codes 0x81, 0x8D, 0x8F, 0x90, and 0x9D are undefined.
var winAnsi = func() [256]rune {
	var t [256]rune
	for i := range t {
		t[i] = rune(i)
	}
	for i := 0; i < 0x20; i++ {
		t[i] = unmapped
	}
	t[0x7F] = unmapped
	high := []rune{0x20AC, unmapped, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021, 0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, unmapped, 0x017D, unmapped,
		unmapped, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014, 0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, unmapped, 0x017E, 0x0178}
	copy(t[0x80:0xA0], high)
	return t
}()

// asciiBase maps the printable ASCII range, which StandardEncoding and
// MacRomanEncoding share except where noted. Their high ranges are not mapped
// here and are reported as unmapped codes.
var asciiBase = func() [256]rune {
	var t [256]rune
	for i := range t {
		t[i] = unmapped
	}
	for i := 0x20; i < 0x7F; i++ {
		t[i] = rune(i)
	}
	return t
}()

var standard = func() [256]rune {
	t := asciiBase
	t[0x27], t[0x60] = 0x2019, 0x2018 // quoteright, quoteleft
	return t
}()

var macRoman = asciiBase

// latin1Names are the glyph names of U+00A0..U+00FF in order.
var latin1Names = strings.Fields(`space exclamdown cent sterling currency yen brokenbar section dieresis copyright ordfeminine guillemotleft logicalnot hyphen registered macron
degree plusminus twosuperior threesuperior acute mu paragraph periodcentered cedilla onesuperior ordmasculine guillemotright onequarter onehalf threequarters questiondown
Agrave Aacute Acircumflex Atilde Adieresis Aring AE Ccedilla Egrave Eacute Ecircumflex Edieresis Igrave Iacute Icircumflex Idieresis
Eth Ntilde Ograve Oacute Ocircumflex Otilde Odieresis multiply Oslash Ugrave Uacute Ucircumflex Udieresis Yacute Thorn germandbls
agrave aacute acircumflex atilde adieresis aring ae ccedilla egrave eacute ecircumflex edieresis igrave iacute icircumflex idieresis
eth ntilde ograve oacute ocircumflex otilde odieresis divide oslash ugrave uacute ucircumflex udieresis yacute thorn ydieresis`)

// asciiNames are the glyph names of U+0020..U+007E in order, as in WinAnsi.
var asciiNames = strings.Fields(`space exclam quotedbl numbersign dollar percent ampersand quotesingle parenleft parenright asterisk plus comma hyphen period slash
zero one two three four five six seven eight nine colon semicolon less equal greater question
at A B C D E F G H I J K L M N O P Q R S T U V W X Y Z bracketleft backslash bracketright asciicircum underscore
grave a b c d e f g h i j k l m n o p q r s t u v w x y z braceleft bar braceright asciitilde`)

// glyphNames maps the glyph names this extractor recognizes in an encoding's
// Differences array. Any other name is an unmapped code. uniXXXX and uXXXX
// forms are decoded separately.
var glyphNames = func() map[string]rune {
	m := map[string]rune{}
	for i, n := range asciiNames {
		m[n] = rune(0x20 + i)
	}
	for i, n := range latin1Names {
		if _, ok := m[n]; !ok {
			m[n] = rune(0xA0 + i)
		}
	}
	for name, r := range map[string]rune{
		"nbspace": 0xA0, "sfthyphen": 0xAD, "middot": 0xB7,
		"Euro": 0x20AC, "quotesinglbase": 0x201A, "florin": 0x0192, "quotedblbase": 0x201E, "ellipsis": 0x2026,
		"dagger": 0x2020, "daggerdbl": 0x2021, "circumflex": 0x02C6, "perthousand": 0x2030, "Scaron": 0x0160,
		"guilsinglleft": 0x2039, "OE": 0x0152, "Zcaron": 0x017D, "quoteleft": 0x2018, "quoteright": 0x2019,
		"quotedblleft": 0x201C, "quotedblright": 0x201D, "bullet": 0x2022, "endash": 0x2013, "emdash": 0x2014,
		"tilde": 0x02DC, "trademark": 0x2122, "scaron": 0x0161, "guilsinglright": 0x203A, "oe": 0x0153,
		"zcaron": 0x017E, "Ydieresis": 0x0178, "fi": 0xFB01, "fl": 0xFB02, "ff": 0xFB00, "ffi": 0xFB03,
		"ffl": 0xFB04, "dotlessi": 0x0131, "Lslash": 0x0141, "lslash": 0x0142, "fraction": 0x2044,
		"minus": 0x2212, "grave": 0x60, "ring": 0x02DA, "caron": 0x02C7, "breve": 0x02D8, "dotaccent": 0x02D9,
		"ogonek": 0x02DB, "hungarumlaut": 0x02DD, "periodcentered": 0xB7, "quotesingle": 0x27,
	} {
		m[name] = r
	}
	return m
}()

// glyphRune resolves a glyph name, including uniXXXX and uXXXX[XX] forms and a
// .suffix variant of a known name.
func glyphRune(name string) rune {
	if r, ok := glyphNames[name]; ok {
		return r
	}
	if base, _, found := strings.Cut(name, "."); found && base != "" {
		return glyphRune(base)
	}
	if strings.HasPrefix(name, "uni") && len(name) == 7 {
		if v, err := strconv.ParseUint(name[3:], 16, 32); err == nil && validScalar(rune(v)) {
			return rune(v)
		}
	}
	if strings.HasPrefix(name, "u") && len(name) >= 5 && len(name) <= 7 {
		if v, err := strconv.ParseUint(name[1:], 16, 32); err == nil && validScalar(rune(v)) {
			return rune(v)
		}
	}
	return unmapped
}

func validScalar(r rune) bool {
	return r >= 0 && r <= 0x10FFFF && (r < 0xD800 || r > 0xDFFF)
}

// codespace is one CMap codespace range: codes of len bytes between lo and hi.
type codespace struct {
	len    int
	lo, hi uint32
}

// mapRange maps codes lo..hi of one length. dst is the UTF-16BE value for lo,
// whose last byte increases with the code; list gives each code its own value.
// seq orders all mappings, so a later one takes precedence.
type mapRange struct {
	len    int
	lo, hi uint32
	dst    []uint16
	list   [][]uint16
	seq    int
}

type single struct {
	dst []uint16
	seq int
}

// toUnicode is a parsed ToUnicode CMap (ISO 32000-1, 9.10.3). Single codes are
// in a map; ranges stay ranges, so a hostile range cannot expand into a huge
// table, and their number is bounded so a lookup stays cheap.
type toUnicode struct {
	spaces  []codespace
	singles map[uint64]single
	ranges  []mapRange
}

const (
	maxCMapBytes   = 1 << 20
	maxCMapEntries = 65536
	maxCMapRanges  = 4096
	maxCodespaces  = 256
)

// parseCMap reads codespacerange, bfchar, and bfrange sections. Anything it
// does not understand is skipped; a code it cannot map stays unmapped.
func parseCMap(data []byte) *toUnicode {
	m := &toUnicode{singles: map[uint64]single{}}
	l := &lexer{data: data}
	entries, seq := 0, 0
	for entries < maxCMapEntries {
		t, err := l.next()
		if err != nil {
			continue
		}
		if t.kind == tokEOF {
			break
		}
		if t.kind != tokOperator {
			continue
		}
		switch t.text {
		case "begincodespacerange":
			for entries < maxCMapEntries && len(m.spaces) < maxCodespaces {
				lo, ok1 := nextString(l)
				if !ok1 {
					break
				}
				hi, ok2 := nextString(l)
				if !ok2 || len(lo) != len(hi) || len(lo) == 0 || len(lo) > 4 {
					break
				}
				m.spaces = append(m.spaces, codespace{len(lo), be(lo), be(hi)})
				entries++
			}
		case "beginbfchar":
			for entries < maxCMapEntries {
				src, ok1 := nextString(l)
				if !ok1 {
					break
				}
				dst, ok2 := nextString(l)
				if !ok2 || len(src) == 0 || len(src) > 4 {
					break
				}
				if u := unitsBounded(dst); u != nil {
					seq++
					m.singles[uint64(len(src))<<32|uint64(be(src))] = single{u, seq}
				}
				entries++
			}
		case "beginbfrange":
			for entries < maxCMapEntries && len(m.ranges) < maxCMapRanges {
				lo, ok1 := nextString(l)
				if !ok1 {
					break
				}
				hi, ok2 := nextString(l)
				if !ok2 || len(lo) != len(hi) || len(lo) == 0 || len(lo) > 4 || be(hi) < be(lo) {
					break
				}
				seq++
				r := mapRange{len: len(lo), lo: be(lo), hi: be(hi), seq: seq}
				t, err := l.next()
				if err != nil {
					break
				}
				switch t.kind {
				case tokString:
					r.dst = unitsBounded(t.text)
				case tokArrayStart:
					for entries < maxCMapEntries {
						item, err := l.next()
						if err != nil || item.kind == tokEOF || item.kind == tokArrayEnd {
							break
						}
						if item.kind != tokString {
							break
						}
						if uint64(len(r.list)) <= uint64(r.hi-r.lo) {
							r.list = append(r.list, unitsBounded(item.text))
						}
						entries++
					}
				}
				if len(r.dst) > 0 || len(r.list) > 0 {
					m.ranges = append(m.ranges, r)
				}
				entries++
			}
		}
	}
	if len(m.ranges) == 0 && len(m.singles) == 0 {
		return nil
	}
	return m
}

func nextString(l *lexer) (string, bool) {
	t, err := l.next()
	return t.text, err == nil && t.kind == tokString
}

func be(s string) uint32 {
	var v uint32
	for i := 0; i < len(s); i++ {
		v = v<<8 | uint32(s[i])
	}
	return v
}

const (
	maxCMapDstUnits  = 64
	maxWSubArrayScan = 16384
)

func units(s string) []uint16 {
	out := make([]uint16, 0, len(s)/2)
	for i := 0; i+1 < len(s); i += 2 {
		out = append(out, uint16(s[i])<<8|uint16(s[i+1]))
	}
	return out
}

func unitsBounded(s string) []uint16 {
	if len(s)/2 > maxCMapDstUnits {
		return nil
	}
	return units(s)
}

// codeLength returns how many bytes the next code takes, using the codespace
// ranges, or fallback when none match. It reports its cost.
func (m *toUnicode) codeLength(b string, fallback int) (int, int) {
	cost := 0
	for n := 1; n <= 4 && n <= len(b); n++ {
		c := be(b[:n])
		for _, s := range m.spaces {
			cost++
			if s.len == n && c >= s.lo && c <= s.hi {
				return n, cost
			}
		}
	}
	return min(fallback, len(b)), cost
}

// lookup returns the text for code and the work it took, honoring the order
// of mappings: a later bfchar or bfrange overrides an earlier one.
func (m *toUnicode) lookup(code uint32, n int) (string, bool, int) {
	best := -1
	var u []uint16
	if s, ok := m.singles[uint64(n)<<32|uint64(code)]; ok {
		best, u = s.seq, s.dst
	}
	cost := 1
	for i := len(m.ranges) - 1; i >= 0 && m.ranges[i].seq > best; i-- {
		cost++
		r := m.ranges[i]
		if r.len != n || code < r.lo || code > r.hi {
			continue
		}
		off := code - r.lo
		switch {
		case r.list != nil:
			if uint64(off) >= uint64(len(r.list)) {
				return "", false, cost
			}
			u = r.list[off]
		case len(r.dst) > 0:
			// Only the last byte of the destination varies within a range.
			last := r.dst[len(r.dst)-1]
			if uint32(last&0xFF)+off > 0xFF {
				return "", false, cost
			}
			u = append(append([]uint16{}, r.dst[:len(r.dst)-1]...), last+uint16(off))
		default:
			return "", false, cost
		}
		break
	}
	if u == nil {
		return "", false, cost
	}
	cost += len(u)
	text := string(utf16.Decode(u))
	if text == "" || strings.ContainsRune(text, 0xFFFD) {
		return "", false, cost
	}
	return text, true, cost
}

const (
	maxCIDWidthEntries      = 8192
	maxCIDWidthScan         = 16384
	maxTotalCIDWidthEntries = 65536
	maxCachedFonts          = 2048
)

// font is the mapping used to turn shown strings into text.
type font struct {
	name         string
	kind         string // simple, composite, type3
	cmap         *toUnicode
	encoding     *[256]rune
	ucs2         bool // a predefined UCS-2 or UTF-16 CMap: codes are UTF-16BE
	codeBytes    int
	reason       string // why codes without a mapping are unmapped
	widths       [256]float64
	missingWidth float64
	cidDefaultW  float64
	cidWidths    map[uint32]float64
}

func loadFontWidths(x *extractor, v pdf.Value, f *font) {
	if x == nil || v.Kind() != pdf.Dict || f == nil {
		return
	}
	desc := v.Key("FontDescriptor")
	if desc.Kind() == pdf.Dict {
		mw := desc.Key("MissingWidth")
		if mw.Kind() == pdf.Integer || mw.Kind() == pdf.Real {
			w := mw.Float64()
			if w > 0 && w <= 10000 {
				f.missingWidth = w
			}
		}
	}
	if f.kind == "composite" {
		df := v.Key("DescendantFonts")
		if df.Kind() == pdf.Array && df.Len() > 0 {
			cid := df.Index(0)
			if cid.Kind() == pdf.Dict {
				dw := cid.Key("DW")
				if dw.Kind() == pdf.Integer || dw.Kind() == pdf.Real {
					w := dw.Float64()
					if w > 0 && w <= 10000 {
						f.cidDefaultW = w
					}
				}
				wArr := cid.Key("W")
				if wArr.Kind() == pdf.Array && wArr.Len() > 0 {
					f.cidWidths = map[uint32]float64{}
					scanned := 0
					for i := 0; i < wArr.Len() && len(f.cidWidths) < maxCIDWidthEntries && scanned < maxCIDWidthScan; {
						if err := x.ctx.Err(); err != nil {
							x.limitErr = err
							return
						}
						scanned++
						x.operators++
						if x.operators > x.limits.Operators {
							x.limitErr = ErrBudget
							return
						}
						startObj := wArr.Index(i)
						if startObj.Kind() != pdf.Integer {
							i++
							continue
						}
						startCID := startObj.Int64()
						if startCID < 0 || startCID > 0xFFFFFFFF || i+1 >= wArr.Len() {
							break
						}
						nextObj := wArr.Index(i + 1)
						switch nextObj.Kind() {
						case pdf.Array:
							for j := 0; j < nextObj.Len() && j < maxWSubArrayScan && len(f.cidWidths) < maxCIDWidthEntries && scanned < maxCIDWidthScan; j++ {
								if scanned&255 == 0 {
									if err := x.ctx.Err(); err != nil {
										x.limitErr = err
										return
									}
								}
								scanned++
								x.operators++
								if x.operators > x.limits.Operators {
									x.limitErr = ErrBudget
									return
								}
								elem := nextObj.Index(j)
								if (elem.Kind() == pdf.Integer || elem.Kind() == pdf.Real) && startCID+int64(j) <= 0xFFFFFFFF {
									w := elem.Float64()
									if w >= 0 && w <= 10000 {
										cidKey := uint32(startCID + int64(j))
										if _, exists := f.cidWidths[cidKey]; !exists {
											if x.totalCIDWidths >= maxTotalCIDWidthEntries {
												x.limitErr = ErrBudget
												return
											}
											x.totalCIDWidths++
										}
										f.cidWidths[cidKey] = w
									}
								}
							}
							i += 2
						case pdf.Integer:
							if i+2 >= wArr.Len() {
								i = wArr.Len()
								continue
							}
							endCID := nextObj.Int64()
							valObj := wArr.Index(i + 2)
							if (valObj.Kind() == pdf.Integer || valObj.Kind() == pdf.Real) && endCID >= startCID && endCID <= 0xFFFFFFFF && endCID-startCID < 4096 {
								w := valObj.Float64()
								if w >= 0 && w <= 10000 {
									for c := startCID; c <= endCID && len(f.cidWidths) < maxCIDWidthEntries && scanned < maxCIDWidthScan; c++ {
										if scanned&255 == 0 {
											if err := x.ctx.Err(); err != nil {
												x.limitErr = err
												return
											}
										}
										scanned++
										x.operators++
										if x.operators > x.limits.Operators {
											x.limitErr = ErrBudget
											return
										}
										cidKey := uint32(c)
										if _, exists := f.cidWidths[cidKey]; !exists {
											if x.totalCIDWidths >= maxTotalCIDWidthEntries {
												x.limitErr = ErrBudget
												return
											}
											x.totalCIDWidths++
										}
										f.cidWidths[cidKey] = w
									}
								}
							}
							i += 3
						default:
							i++
						}
					}
				}
			}
		}
		return
	}
	firstObj, lastObj, wArr := v.Key("FirstChar"), v.Key("LastChar"), v.Key("Widths")
	if firstObj.Kind() != pdf.Integer || lastObj.Kind() != pdf.Integer || wArr.Kind() != pdf.Array {
		return
	}
	first, last := firstObj.Int64(), lastObj.Int64()
	if first < 0 || last < first || first > 255 {
		return
	}
	if last > 255 {
		last = 255
	}
	limit := min(wArr.Len(), int(last-first+1), 256-int(first))
	for j := 0; j < limit; j++ {
		elem := wArr.Index(j)
		if elem.Kind() == pdf.Integer || elem.Kind() == pdf.Real {
			w := elem.Float64()
			if w > 0 && w <= 10000 {
				f.widths[int(first)+j] = w
			}
		}
	}
}

func (f *font) defaultGlyphWidth(code uint32, n int) float64 {
	if f == nil {
		return 500
	}
	if f.kind == "composite" {
		if f.cidWidths != nil {
			if w, ok := f.cidWidths[code]; ok {
				return w
			}
		}
		if f.cidDefaultW > 0 {
			return f.cidDefaultW
		}
		if f.missingWidth > 0 {
			return f.missingWidth
		}
		return 500
	}
	if n == 1 && code < 256 && f.widths[code] > 0 {
		return f.widths[code]
	}
	if f.missingWidth > 0 {
		return f.missingWidth
	}
	if n == 1 && code == ' ' {
		return 280
	}
	return 500
}

// effectiveSpaceWidth returns the width of a space character in text space.
func (f *font) effectiveSpaceWidth(fontSize, charSpace, wordSpace, hScale float64) float64 {
	if !finite(fontSize) || !finite(charSpace) || !finite(wordSpace) || !finite(hScale) {
		return 3.36
	}
	w := 280.0
	if f != nil && f.kind != "composite" && f.widths[' '] > 0 {
		w = f.widths[' ']
	} else if f != nil && f.kind == "composite" && f.cidWidths != nil && f.cidWidths[' '] > 0 {
		w = f.cidWidths[' ']
	}
	scale := hScale / 100.0
	if !finite(scale) || scale <= 0 {
		scale = 1
	}
	res := ((w/1000.0)*fontSize + charSpace + wordSpace) * scale
	if !finite(res) || res < 0.2 {
		fallback := 0.28 * math.Abs(fontSize) * scale
		if !finite(fallback) || fallback < 0.2 {
			return 0.2
		}
		return fallback
	}
	return res
}

// widthInTextSpace computes total horizontal text-space advance for s.
func (f *font) widthInTextSpace(s string, fontSize, charSpace, wordSpace, hScale float64) float64 {
	if f == nil || s == "" || !finite(fontSize) || !finite(charSpace) || !finite(wordSpace) || !finite(hScale) {
		return 0
	}
	scale := hScale / 100.0
	if !finite(scale) || scale <= 0 {
		scale = 1
	}
	total := 0.0
	if f.ucs2 {
		for i := 0; i+1 < len(s); i += 2 {
			code := uint32(s[i])<<8 | uint32(s[i+1])
			w := f.defaultGlyphWidth(code, 2)
			total += ((w/1000.0)*fontSize + charSpace) * scale
		}
		if !finite(total) {
			return 0
		}
		return total
	}
	for i := 0; i < len(s); {
		n := max(1, f.codeBytes)
		if f.cmap != nil {
			n, _ = f.cmap.codeLength(s[i:], f.codeBytes)
		}
		n = max(1, min(n, len(s)-i))
		code := be(s[i : i+n])
		i += n
		w := f.defaultGlyphWidth(code, n)
		extra := 0.0
		if n == 1 && code == ' ' {
			extra = wordSpace
		}
		total += ((w/1000.0)*fontSize + charSpace + extra) * scale
	}
	if !finite(total) {
		return 0
	}
	return total
}

// decode returns the text of one shown string, the number of codes that could
// not be mapped, and the work done. It stops with ok false when the work would
// exceed budget, decoded UTF-8 bytes would exceed textBudget, or ctx is done.
func (f *font) decode(ctx context.Context, s string, budget, textBudget int) (string, int, int, bool) {
	if textBudget < 0 {
		return "", 0, 1, false
	}
	var b strings.Builder
	missing, cost := 0, 0
	switch {
	case f.kind == "type3":
		return "", len(s), 1, true
	case f.ucs2:
		if len(s)%2 != 0 {
			missing++
		}
		for i := 0; i+1 < len(s); i += 2 {
			cost++
			if cost > budget {
				return "", 0, cost, false
			}
			if cost&4095 == 0 && ctx.Err() != nil {
				return "", 0, cost, false
			}
			u1 := uint16(s[i])<<8 | uint16(s[i+1])
			var r rune
			if utf16.IsSurrogate(rune(u1)) && i+3 < len(s) {
				u2 := uint16(s[i+2])<<8 | uint16(s[i+3])
				dec := utf16.DecodeRune(rune(u1), rune(u2))
				if dec != 0xFFFD {
					r = dec
					i += 2
				} else {
					r = 0xFFFD
				}
			} else {
				r = rune(u1)
				if utf16.IsSurrogate(r) {
					r = 0xFFFD
				}
			}
			switch {
			case r == 0xFFFD || r == 0x7F:
				if r == 0x7F {
					b.WriteByte(' ')
				} else {
					missing++
				}
			case r == '\t' || r == ' ':
				b.WriteByte(' ')
			case r >= 0x20:
				b.WriteRune(r)
			default:
				missing++
			}
			if b.Len() > textBudget {
				return "", 0, cost, false
			}
		}
		return b.String(), missing, cost + 1, cost <= budget
	}
	// Short runs in a simple font often already contain the mapped text.
	// Check the actual table (including Differences) before reusing the
	// string. Keep longer runs on the regular cancellation-checking path.
	if f.cmap == nil && f.codeBytes == 1 && f.encoding != nil && len(s) <= 4096 &&
		len(s) <= budget && len(s) <= textBudget && ctx.Err() == nil {
		i := 0
		for i < len(s) && s[i] < utf8.RuneSelf && f.encoding[s[i]] == rune(s[i]) {
			i++
		}
		if i == len(s) {
			return s, 0, i, true
		}
	}
	for i := 0; i < len(s); {
		if cost > budget {
			return "", 0, cost, false
		}
		if cost&4095 == 0 && ctx.Err() != nil {
			return "", 0, cost, false
		}
		n := f.codeBytes
		if f.cmap != nil {
			var c int
			n, c = f.cmap.codeLength(s[i:], f.codeBytes)
			cost += c
		}
		n = max(1, min(n, len(s)-i))
		code := be(s[i : i+n])
		i += n
		cost++
		if f.cmap != nil {
			text, ok, c := f.cmap.lookup(code, n)
			cost += c
			if ok {
				if b.Len()+len(text) > textBudget {
					return "", 0, cost, false
				}
				b.WriteString(clean(text))
				continue
			}
		}
		if f.encoding != nil && n == 1 {
			if r := f.encoding[code]; r != unmapped {
				if b.Len()+utf8.RuneLen(r) > textBudget {
					return "", 0, cost, false
				}
				b.WriteRune(r)
				continue
			}
		}
		missing++
	}
	return b.String(), missing, cost, cost <= budget
}

// clean replaces control characters from a mapping with spaces.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7F || r == 0xFFFD {
			return ' '
		}
		return r
	}, s)
}
