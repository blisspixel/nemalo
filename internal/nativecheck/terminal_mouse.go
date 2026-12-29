package nativecheck

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/blisspixel/nemalo/internal/library"
)

func (s *suite) mouseFixtures() {
	s.mkdir("mouse-books")
	s.mkdir("mouse-library")
	if !s.guard() {
		return
	}
	lib := s.path("mouse-library")
	_, err := library.Initialize(s.ctx, lib)
	s.fail(err)
	for i := 1; i <= 55 && s.guard(); i++ {
		title := fmt.Sprintf("Pointer %02d", i)
		name := "mouse-books/" + title + ".epub"
		data, err := repeatedHeadingsBookFixture(title, "en", "9780306406157", title, "Second part")
		s.fail(err)
		s.write(name, data)
		if !s.guard() {
			return
		}
		req := library.ImportRequest{Library: lib, Source: s.path(name)}
		preview, err := library.Import(s.ctx, req)
		s.fail(err)
		if !s.guard() {
			return
		}
		req.Apply, req.Plan = true, preview.Plan
		held, err := library.Import(s.ctx, req)
		s.fail(err)
		s.require(held.Applied && held.Reason == "unscanned", "mouse fixture import failed")
	}
}

func (d *terminalDriver) mouse(lib string) {
	d.observe("startup", 0, containsScreen("Nemalo", "[Home]", "mcp serve"))
	d.send("\x1b6")
	d.send(lib)
	d.key("holdings", "\r", containsScreen("1 of 55"))
	d.focusResults()
	for _, width := range []int{80, 120} {
		if !d.suite.guard() {
			return
		}
		d.mouseLayout(width)
	}
	d.send("\x03")
}

var mouseTerminalCases = func() []string {
	ids := []string{"startup", "holdings"}
	for _, width := range []string{"80-", "120-"} {
		for _, step := range []string{
			"layout", "click", "wheel-down", "key-up", "wheel-up", "key-down", "filter", "filtered-click", "unfilter",
			"double-click", "details-resize", "details-back", "list-return", "end",
			"down-51", "down-52", "down-53", "down-54", "down-55", "up-54", "up-53", "up-52", "up-51", "up-50",
			"return", "catalog-up", "catalog-return", "blank-key", "blank-return", "empty", "restore", "previous", "home",
		} {
			ids = append(ids, width+step)
		}
	}
	return append(ids, "exit")
}()

func selectedHolding(n int) func(terminalScreen) bool {
	return func(f terminalScreen) bool {
		title := fmt.Sprintf("Pointer %02d", n)
		if !f.cursorHidden || !containsScreen(fmt.Sprintf(" %d of 55 ", n), fmt.Sprintf("> %2d  %s ", n, title), "Space item actions")(f) {
			return false
		}
		return f.width != 120 || strings.Contains(f.text, "│ "+title+" ")
	}
}

// The fixture uses single-cell text. Locate the actual title row after
// reflow, then keep the same one-based SGR coordinates across page changes.
func (d *terminalDriver) mouseCell(f terminalScreen, label string, dy int) string {
	for y, line := range strings.Split(f.text, "\n") {
		if prefix, _, ok := strings.Cut(line, label); ok {
			return fmt.Sprintf(";%d;%d", utf8.RuneCountInString(prefix)+5, y+1+dy)
		}
	}
	d.suite.fail(fmt.Errorf("missing mouse label %q", label))
	return ""
}

func (d *terminalDriver) mouseLayout(width int) {
	prefix := fmt.Sprintf("%d-", width)
	before, err := d.session.resize(width, 34)
	if err != nil {
		d.save(prefix+"layout", d.session.screen(), err)
		return
	}
	f := d.observe(prefix+"layout", before, func(f terminalScreen) bool { return f.width == width && f.height == 34 && selectedHolding(1)(f) })
	cell := d.mouseCell(f, " 2  Pointer 02 ", 0)
	click := func(c string) string { return "\x1b[<0" + c + "M\x1b[<0" + c + "m" }
	down := func(c string) string { return "\x1b[<65" + c + "M" }
	up := func(c string) string { return "\x1b[<64" + c + "M" }
	d.key(prefix+"click", click(cell), selectedHolding(2))
	d.key(prefix+"wheel-down", down(cell), selectedHolding(3))
	d.key(prefix+"key-up", "\x1b[A", selectedHolding(2))
	d.key(prefix+"wheel-up", up(cell), selectedHolding(1))
	d.key(prefix+"key-down", "\x1b[B", selectedHolding(2))
	f = d.key(prefix+"filter", "/Pointer 1\r", containsScreen("Filter kept: 10 of 50", ">  1  Pointer 10", " 2  Pointer 11"))
	d.key(prefix+"filtered-click", click(d.mouseCell(f, " 2  Pointer 11 ", 0)), containsScreen(">  2  Pointer 11", "10 of 50"))
	f = d.key(prefix+"unfilter", "\x1b", selectedHolding(2))
	// Deliver both clicks in a single write. The row is initially unselected.
	details := containsScreen(": details", "Pointer 03", "Review: unscanned", "Identity")
	d.key(prefix+"double-click", strings.Repeat(click(d.mouseCell(f, " 3  Pointer 03 ", 0)), 2), details)
	other := 120
	if width == 120 {
		other = 80
	}
	for _, size := range []struct {
		id string
		w  int
	}{{"details-resize", other}, {"details-back", width}} {
		if !d.suite.guard() {
			return
		}
		before, err := d.session.resize(size.w, 34)
		if err != nil {
			d.save(prefix+size.id, d.session.screen(), err)
			return
		}
		d.observe(prefix+size.id, before, func(f terminalScreen) bool {
			return f.width == size.w && f.height == 34 && details(f)
		})
	}
	d.key(prefix+"list-return", "\x1b", selectedHolding(3))
	f = d.key(prefix+"end", "\x1b[F", selectedHolding(50))
	cell = d.mouseCell(f, "50  Pointer 50 ", -1)
	// A blank double click must leave the list ready for the next wheel.
	d.send(strings.Repeat(click(cell), 2))
	for i := 51; i <= 55; i++ {
		d.key(fmt.Sprintf("%sdown-%d", prefix, i), down(cell), selectedHolding(i))
	}
	for i := 54; i >= 50; i-- {
		d.key(fmt.Sprintf("%sup-%d", prefix, i), up(cell), selectedHolding(i))
	}
	f = d.key(prefix+"return", down(cell), selectedHolding(51))
	d.send(down(d.mouseCell(f, "Catalog ", 0)))
	// A catalog wheel must not substitute for the later blank-area wheel.
	d.key(prefix+"catalog-up", "\x1b[A", selectedHolding(50))
	f = d.key(prefix+"catalog-return", "\x1b[B", selectedHolding(51))
	cell = d.mouseCell(f, "55  Pointer 55 ", 3)
	d.send(click(cell))
	d.key(prefix+"blank-key", "\x1b[B", selectedHolding(52))
	d.key(prefix+"blank-return", "\x1b[A", selectedHolding(51))
	d.key(prefix+"empty", down(cell), selectedHolding(52))
	d.key(prefix+"restore", "\x1b[A", selectedHolding(51))
	d.key(prefix+"previous", up(cell), selectedHolding(50))
	d.key(prefix+"home", "\x1b[H", selectedHolding(1))
}
