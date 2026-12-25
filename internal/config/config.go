// Package config resolves configuration without creating directories or accessing a library.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const maxConfigBytes = 64 << 10

type Config struct {
	// SchemaVersion is optional; absent means 1. A higher one is refused
	// (decision 0098).
	SchemaVersion int    `json:"schema_version,omitempty"`
	Library       string `json:"library,omitempty"`
	Review        string `json:"review,omitempty"`
	// GutenbergCatalog is an absolute path of a local pg_catalog.csv.
	// Search and evaluation read this file and do not contact gutenberg.org.
	GutenbergCatalog string `json:"gutenberg_catalog,omitempty"`
	// OnDetection is what acquisition does with a download the scanner flags:
	// "quarantine" (the default when empty) or "delete".
	OnDetection string `json:"on_detection,omitempty"`
	// Covers is "off" to stop the TUI drawing EPUB covers; empty or "on"
	// draws them where the terminal supports it (decision 0105).
	Covers string `json:"covers,omitempty"`
	// Theme selects the visual appearance: "system" (the default when empty),
	// "light", or "dark" (decision 0122).
	Theme string `json:"theme,omitempty"`
	// Network is whether mcp serve registers catalog tools. Nil and true
	// leave them on. False turns them off. --no-network and --allow-network
	// override this field (decision 0111).
	Network *bool `json:"network,omitempty"`
	// Quiet omits repeated standing limitation and rights notices in CLI
	// text and JSON output when true (decision 0141).
	Quiet bool `json:"quiet,omitempty"`
}

type Paths struct {
	Config string `json:"config"`
	State  string `json:"state"`
	Cache  string `json:"cache"`
}

// PlatformPaths is explicit about platform and environment so path policy is testable.
func PlatformPaths(platform, home string, env func(string) string) (Paths, error) {
	var p Paths
	switch platform {
	case "linux":
		p = Paths{xdg(env("XDG_CONFIG_HOME"), filepath.Join(home, ".config")), xdg(env("XDG_STATE_HOME"), filepath.Join(home, ".local", "state")), xdg(env("XDG_CACHE_HOME"), filepath.Join(home, ".cache"))}
	case "darwin":
		p = Paths{filepath.Join(home, "Library", "Application Support"), filepath.Join(home, "Library", "Application Support"), filepath.Join(home, "Library", "Caches")}
	case "windows":
		p = Paths{env("APPDATA"), env("LOCALAPPDATA"), env("LOCALAPPDATA")}
	default:
		return p, fmt.Errorf("unsupported platform %q", platform)
	}
	for _, path := range []string{home, p.Config, p.State, p.Cache} {
		if !filepath.IsAbs(path) {
			return Paths{}, errors.New("home and platform directories must be absolute")
		}
	}
	return Paths{filepath.Join(p.Config, "nemalo", "config.json"), filepath.Join(p.State, "nemalo", "state"), filepath.Join(p.Cache, "nemalo")}, nil
}

func xdg(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func DefaultPaths() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	return PlatformPaths(runtime.GOOS, home, os.Getenv)
}

// Error is a fault in the configuration file or a value layered onto it.
// It names the file. A JSON syntax or type fault also names the 1-based
// line and column. It does not wrap io.ErrUnexpectedEOF, so a truncated
// file is not described as a closed connection.
type Error struct {
	Path   string
	Line   int
	Column int
	Detail string
}

func (e *Error) Error() string {
	if e == nil || e.Detail == "" {
		return "configuration error"
	}
	if e.Line > 0 {
		return fmt.Sprintf("%s:%d:%d: %s", e.Path, e.Line, e.Column, e.Detail)
	}
	if e.Path == "" {
		return e.Detail
	}
	return e.Path + ": " + e.Detail
}

func configFault(path, detail string) error {
	return &Error{Path: path, Detail: detail}
}

// Load applies file < environment < flags. An explicitly named missing file is an error.
func Load(path string, explicit bool, env func(string) string, overrides Config) (Config, error) {
	var c Config
	f, err := os.Open(path)
	if err == nil {
		defer f.Close()
		info, statErr := f.Stat()
		if statErr != nil {
			return c, configFault(path, "could not read the file")
		}
		if !info.Mode().IsRegular() || info.Size() > maxConfigBytes {
			return c, configFault(path, "configuration must be a regular file no larger than 64 KiB")
		}
		raw, err := io.ReadAll(io.LimitReader(f, maxConfigBytes+1))
		if err != nil {
			return c, configFault(path, "could not read the file")
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		var object *Config
		if err := dec.Decode(&object); err != nil {
			return c, jsonFault(path, raw, err)
		}
		if object == nil {
			return c, configFault(path, "configuration must be a JSON object")
		}
		c = *object
		if err := dec.Decode(new(any)); err != io.EOF {
			return c, configFault(path, "configuration must contain exactly one JSON object")
		}
		if c.SchemaVersion < 0 || c.SchemaVersion > 1 {
			return c, configFault(path, fmt.Sprintf("configuration schema_version %d is not supported; it may come from a newer Nemalo", c.SchemaVersion))
		}
	} else if explicit || !errors.Is(err, os.ErrNotExist) {
		detail := "could not open the file"
		if errors.Is(err, os.ErrNotExist) {
			detail = "the file does not exist"
		} else if errors.Is(err, os.ErrPermission) {
			detail = "permission denied"
		}
		return c, configFault(path, detail)
	}
	if v := env("NEMALO_LIBRARY"); v != "" {
		c.Library = v
	}
	if v := env("NEMALO_REVIEW"); v != "" {
		c.Review = v
	}
	if v := env("NEMALO_GUTENBERG_CATALOG"); v != "" {
		c.GutenbergCatalog = v
	}
	if v := env("NEMALO_THEME"); v != "" {
		c.Theme = v
	}
	if v := env("NEMALO_COVERS"); v != "" {
		c.Covers = strings.ToLower(v)
	}
	if v := env("NEMALO_QUIET"); v != "" {
		quiet, quietErr := parseConfigBool(v)
		if quietErr != nil {
			return c, configFault(path, "NEMALO_QUIET must be true or false")
		}
		c.Quiet = quiet
	}
	if overrides.Library != "" {
		c.Library = overrides.Library
	}
	if overrides.Review != "" {
		c.Review = overrides.Review
	}
	if overrides.GutenbergCatalog != "" {
		c.GutenbergCatalog = overrides.GutenbergCatalog
	}
	if overrides.Theme != "" {
		c.Theme = overrides.Theme
	}
	if overrides.Quiet {
		c.Quiet = true
	}
	for _, value := range []string{c.Library, c.Review} {
		if value != "" && !filepath.IsAbs(value) {
			return c, configFault(path, "library and review paths must be absolute")
		}
	}
	if c.GutenbergCatalog != "" && !filepath.IsAbs(c.GutenbergCatalog) {
		return c, configFault(path, "gutenberg catalog path must be absolute")
	}
	if c.OnDetection != "" && c.OnDetection != "quarantine" && c.OnDetection != "delete" {
		return c, configFault(path, "on_detection must be quarantine or delete")
	}
	if c.Covers != "" && c.Covers != "on" && c.Covers != "off" {
		return c, configFault(path, "covers must be on or off")
	}
	if c.Theme != "" && c.Theme != "system" && c.Theme != "light" && c.Theme != "dark" {
		return c, configFault(path, "theme must be system, light, or dark")
	}
	if c.Library != "" && c.Review != "" && (within(c.Library, c.Review) || within(c.Review, c.Library)) {
		return c, configFault(path, "library and review directories must not overlap")
	}
	return c, nil
}

// jsonFault names the file and, when the decoder reports one, the position.
// The returned error does not wrap err.
func jsonFault(path string, raw []byte, err error) error {
	var syn *json.SyntaxError
	if errors.As(err, &syn) {
		line, col := jsonPosition(raw, syn.Offset)
		return &Error{Path: path, Line: line, Column: col, Detail: syn.Error()}
	}
	var typ *json.UnmarshalTypeError
	if errors.As(err, &typ) {
		line, col := jsonPosition(raw, typ.Offset)
		name := typ.Field
		if name == "" {
			name = "value"
		}
		return &Error{Path: path, Line: line, Column: col, Detail: name + " is a " + typ.Value + ", expected " + typ.Type.String()}
	}
	if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
		line, col := jsonPosition(raw, int64(len(raw))+1)
		return &Error{Path: path, Line: line, Column: col, Detail: "the file ended before the JSON object finished"}
	}
	return configFault(path, err.Error())
}

// jsonPosition converts a 1-based encoding/json byte offset into a line and column.
func jsonPosition(raw []byte, offset int64) (int, int) {
	if offset <= 0 {
		return 1, 1
	}
	index := offset - 1
	if index > int64(len(raw)) {
		index = int64(len(raw))
	}
	line, col := 1, 1
	for i := int64(0); i < index; i++ {
		if raw[i] == '\n' {
			line++
			col = 1
			continue
		}
		col++
	}
	return line, col
}

func within(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	return err == nil && filepath.IsLocal(rel)
}

func parseConfigBool(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	default:
		return false, errors.New("invalid boolean")
	}
}
