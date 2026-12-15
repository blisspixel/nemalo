// Package theme defines Nemalo's selective-color light, dark, and system theme contract.
//
// Over 95% of a reading surface stays neutral canvas, primary ink, and muted
// secondary ink; semantic color appears only for focus, status, explicit network
// actions, and the active reader focal cue. Every meaning remains legible
// without color.
package theme

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Mode selects how interfaces resolve visual appearance.
type Mode string

const (
	// ModeSystem follows the host terminal or operating system appearance.
	ModeSystem Mode = "system"
	// ModeLight uses a warm paper reading surface with deep charcoal ink.
	ModeLight Mode = "light"
	// ModeDark uses a matte dark slate surface with soft warm off-white ink.
	ModeDark Mode = "dark"
)

// Palette defines semantic RGB hex tokens shared across TUI explicit themes
// and native desktop shells.
type Palette struct {
	Name         string `json:"name"`
	Surface      string `json:"surface"`
	SurfaceAlt   string `json:"surface_alt"`
	Border       string `json:"border"`
	BorderFocus  string `json:"border_focus"`
	Ink          string `json:"ink"`
	Muted        string `json:"muted"`
	Accent       string `json:"accent"`
	Success      string `json:"success"`
	Warning      string `json:"warning"`
	Danger       string `json:"danger"`
	Network      string `json:"network"`
	ReaderAccent string `json:"reader_accent"`
	HighlightBg  string `json:"highlight_bg"`
}

// Spec describes the complete theme configuration and both semantic palettes
// for consumers such as native desktop shells.
type Spec struct {
	DefaultMode Mode    `json:"default_mode"`
	Light       Palette `json:"light"`
	Dark        Palette `json:"dark"`
}

// Normalize validates and normalizes a theme mode string. Empty input selects
// ModeSystem.
func Normalize(raw string) (Mode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", string(ModeSystem):
		return ModeSystem, nil
	case string(ModeLight):
		return ModeLight, nil
	case string(ModeDark):
		return ModeDark, nil
	default:
		return "", errors.New("theme must be system, light, or dark")
	}
}

// Next cycles system -> light -> dark -> system.
func Next(m Mode) Mode {
	switch m {
	case ModeSystem, "":
		return ModeLight
	case ModeLight:
		return ModeDark
	case ModeDark:
		return ModeSystem
	default:
		return ModeSystem
	}
}

// Light returns the warm-paper light reading palette.
func Light() Palette {
	return Palette{
		Name:         string(ModeLight),
		Surface:      "#FAF8F4",
		SurfaceAlt:   "#F1EDE4",
		Border:       "#D6CFC2",
		BorderFocus:  "#1D4ED8",
		Ink:          "#1C1917",
		Muted:        "#57534E",
		Accent:       "#1D4ED8",
		Success:      "#166534",
		Warning:      "#92400E",
		Danger:       "#B91C1C",
		Network:      "#0E7490",
		ReaderAccent: "#A63408",
		HighlightBg:  "#EFE6D5",
	}
}

// Dark returns the matte-slate dark reading palette.
func Dark() Palette {
	return Palette{
		Name:         string(ModeDark),
		Surface:      "#16181D",
		SurfaceAlt:   "#1E2128",
		Border:       "#313641",
		BorderFocus:  "#60A5FA",
		Ink:          "#E7E5E4",
		Muted:        "#A1A1AA",
		Accent:       "#60A5FA",
		Success:      "#4ADE80",
		Warning:      "#FBBF24",
		Danger:       "#F87171",
		Network:      "#22D3EE",
		ReaderAccent: "#FB923C",
		HighlightBg:  "#2A2F3A",
	}
}

// ForMode returns the explicit palette for ModeLight or ModeDark. ModeSystem
// returns ok=false so terminals keep their adaptive host ANSI palette and
// native shells follow OS appearance.
func ForMode(m Mode) (Palette, bool) {
	switch m {
	case ModeLight:
		return Light(), true
	case ModeDark:
		return Dark(), true
	default:
		return Palette{}, false
	}
}

// DefaultSpec returns the shared specification for desktop and RPC consumers.
func DefaultSpec() Spec {
	return Spec{
		DefaultMode: ModeSystem,
		Light:       Light(),
		Dark:        Dark(),
	}
}

// ContrastRatio returns the WCAG 2.1 contrast ratio (1.0 to 21.0) between two
// #RRGGBB colors.
func ContrastRatio(hexA, hexB string) (float64, error) {
	la, err := relativeLuminance(hexA)
	if err != nil {
		return 0, err
	}
	lb, err := relativeLuminance(hexB)
	if err != nil {
		return 0, err
	}
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05), nil
}

func relativeLuminance(hex string) (float64, error) {
	if len(hex) != 7 || hex[0] != '#' {
		return 0, fmt.Errorf("invalid hex color %q", hex)
	}
	r, err := strconv.ParseUint(hex[1:3], 16, 8)
	if err != nil {
		return 0, fmt.Errorf("invalid hex color %q", hex)
	}
	g, err := strconv.ParseUint(hex[3:5], 16, 8)
	if err != nil {
		return 0, fmt.Errorf("invalid hex color %q", hex)
	}
	b, err := strconv.ParseUint(hex[5:7], 16, 8)
	if err != nil {
		return 0, fmt.Errorf("invalid hex color %q", hex)
	}
	return 0.2126*linearChannel(float64(r)/255) + 0.7152*linearChannel(float64(g)/255) + 0.0722*linearChannel(float64(b)/255), nil
}

func linearChannel(v float64) float64 {
	if v <= 0.03928 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}
