package nativecheck

import (
	"strings"
	"unicode/utf8"
)

// keyboard continues the Read session with the existing EPUB. At minimum
// width, verify the empty filter, recovery and both directions of the F6
// focus change using only the Actions palette and ordinary editing keys.
func (d *terminalDriver) keyboard() {
	d.key("keyboard-units", "u", containsScreen("Parts listed", "Unit 0: text.xhtml"))
	if !d.suite.guard() {
		return
	}
	// Keep enough rows for the excerpt's locator below a wrapped library path.
	before, err := d.session.resize(40, 36)
	if err != nil {
		d.save("keyboard-narrow", d.session.screen(), err)
		return
	}
	d.observe("keyboard-narrow", before, func(f terminalScreen) bool {
		return f.width == 40 && f.height == 36 && containsScreen("[Read]", "Unit 0: text.xhtml", "Enter read")(f)
	})

	d.key("filter-empty", "/zzz", func(f terminalScreen) bool {
		lines := strings.Split(f.text, "\n")
		if f.cursorHidden || f.cursorY < 0 || f.cursorY >= len(lines) {
			return false
		}
		const field = "> Filter zzz"
		prefix, _, ok := strings.Cut(lines[f.cursorY], field)
		return ok && f.cursorX == utf8.RuneCountInString(prefix)+len(field) &&
			containsScreen("No matching items", "Backspace edits. Esc restores.", "Filter this page offline.", "Esc restores the list.")(f)
	})
	d.key("filter-kept", "\r", func(f terminalScreen) bool {
		return f.cursorHidden && containsScreen("Filter kept", "No matching items", "/ edits. Esc restores.")(f)
	})
	d.key("filter-blocked", "p", containsScreen("No matching items. Edit with /", "Esc to restore the list.", "Filter zzz", "/ edits. Esc restores."))
	d.key("filter-restored", "\x1b", containsScreen("Filter cleared", "Unit 0: text.xhtml"))

	d.send("\x0freturn to the fields")
	d.key("keyboard-fields", "\r", func(f terminalScreen) bool {
		lines := strings.Split(f.text, "\n")
		return !f.cursorHidden && f.cursorY >= 0 && f.cursorY < len(lines) &&
			strings.Contains(lines[f.cursorY], "> Catalog") && strings.Contains(f.text, "Unit 0: text.xhtml")
	})
	d.send("\x0fbrowse the results")
	d.key("keyboard-browse", "\r", func(f terminalScreen) bool {
		return f.cursorHidden && containsScreen("Unit 0: text.xhtml", "Enter read")(f)
	})
	d.key("keyboard-excerpt", "\r", containsScreen("Bounded range delivered", "Unit 0 | bytes 0..4096"))
}
