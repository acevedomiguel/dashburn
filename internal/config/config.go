// Package config reads the non-secret settings DashBurn derives from the
// configuration files already on the machine. It never writes them and never
// stores a credential.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/acevedomiguel/burnblocks/kimi"
)

// DefaultRefreshInterval is the automatic polling interval each provider uses
// when its own configuration does not specify one.
const DefaultRefreshInterval = 30 * time.Second

// MinRefreshInterval is the floor for a positive automatic interval. A value of
// zero disables automatic refresh and leaves manual refresh available.
const MinRefreshInterval = 10 * time.Second

// KimiSettings is the non-secret Kimi Code settings.
type KimiSettings struct {
	Enabled         bool
	BaseURL         string
	RefreshInterval time.Duration
	Keyring         bool
	Theme           string
	Color           string
}

// OpenRouterSettings is the non-secret OpenRouter settings.
type OpenRouterSettings struct {
	RefreshInterval time.Duration
	Keyring         bool
	Theme           string
	Color           string
}

// Settings bundles both providers' resolved settings.
type Settings struct {
	Kimi       KimiSettings
	OpenRouter OpenRouterSettings
}

// Overrides carries explicit command-line flags, which win over everything
// else.
type Overrides struct {
	RefreshInterval *time.Duration
	NoColor         bool
}

// DefaultKimi returns the built-in non-secret Kimi Code defaults.
func DefaultKimi() KimiSettings {
	return KimiSettings{
		Enabled:         true,
		BaseURL:         kimi.DefaultBaseURL,
		RefreshInterval: DefaultRefreshInterval,
		Keyring:         true,
		Theme:           "auto",
		Color:           "auto",
	}
}

// DefaultOpenRouter returns the built-in non-secret OpenRouter defaults.
func DefaultOpenRouter() OpenRouterSettings {
	return OpenRouterSettings{
		RefreshInterval: DefaultRefreshInterval,
		Keyring:         true,
		Theme:           "auto",
		Color:           "auto",
	}
}

// kimiFile is the lenient view of the Kimi Code configuration file. Unknown
// keys are ignored: the file may have been written by another tool, which
// rejects its own unknown keys already.
type kimiFile struct {
	Version         int           `yaml:"version"`
	Enabled         *bool         `yaml:"enabled"`
	RefreshInterval time.Duration `yaml:"refresh_interval"`
	BaseURL         string        `yaml:"base_url"`
	Theme           string        `yaml:"theme"`
	Color           string        `yaml:"color"`
	Keyring         *bool         `yaml:"keyring"`
}

// routeBurnFile is the lenient view of the OpenRouter configuration file.
type routeBurnFile struct {
	Version         int           `yaml:"version"`
	RefreshInterval time.Duration `yaml:"refresh_interval"`
	Theme           string        `yaml:"theme"`
	Color           string        `yaml:"color"`
	Keyring         *bool         `yaml:"keyring"`
}

// Load resolves both providers' settings from their configuration files and the
// environment overrides the siblings honour. A missing file is not an error; an
// unreadable or malformed file degrades to the built-in default and produces a
// human-readable warning.
func Load(paths Paths, env map[string]string) (Settings, []string) {
	lookup := func(key string) string {
		if env != nil {
			return strings.TrimSpace(env[key])
		}
		return strings.TrimSpace(os.Getenv(key))
	}

	// lookupAny returns the first non-empty value among names, so a generic
	// variable wins over its legacy alias.
	lookupAny := func(fn func(string) string, names ...string) string {
		for _, name := range names {
			if v := fn(name); v != "" {
				return v
			}
		}
		return ""
	}

	s := Settings{Kimi: DefaultKimi(), OpenRouter: DefaultOpenRouter()}
	var warnings []string

	var kimi kimiFile
	if err := readYAML(firstExisting(paths.KimiConfigFile, paths.KimiLegacyConfigFile), &kimi); err != nil {
		warnings = append(warnings, "Kimi Code config: "+err.Error())
	} else {
		if kimi.Enabled != nil {
			s.Kimi.Enabled = *kimi.Enabled
		}
		if strings.TrimSpace(kimi.BaseURL) != "" {
			s.Kimi.BaseURL = strings.TrimSpace(kimi.BaseURL)
		}
		if kimi.RefreshInterval != 0 {
			s.Kimi.RefreshInterval = kimi.RefreshInterval
		}
		if kimi.Keyring != nil {
			s.Kimi.Keyring = *kimi.Keyring
		}
		if strings.TrimSpace(kimi.Theme) != "" {
			s.Kimi.Theme = strings.TrimSpace(kimi.Theme)
		}
		if strings.TrimSpace(kimi.Color) != "" {
			s.Kimi.Color = strings.TrimSpace(kimi.Color)
		}
	}

	var or routeBurnFile
	if err := readYAML(firstExisting(paths.OpenRouterConfigFile, paths.OpenRouterLegacyConfigFile), &or); err != nil {
		warnings = append(warnings, "OpenRouter config: "+err.Error())
	} else {
		if or.RefreshInterval != 0 {
			s.OpenRouter.RefreshInterval = or.RefreshInterval
		}
		if or.Keyring != nil {
			s.OpenRouter.Keyring = *or.Keyring
		}
		if strings.TrimSpace(or.Theme) != "" {
			s.OpenRouter.Theme = strings.TrimSpace(or.Theme)
		}
		if strings.TrimSpace(or.Color) != "" {
			s.OpenRouter.Color = strings.TrimSpace(or.Color)
		}
	}

	// Environment overrides. The generic name wins over its legacy alias.
	if v := lookupAny(lookup, "KIMI_DISABLED", "KIMIBURN_DISABLED"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			s.Kimi.Enabled = !b
		} else {
			warnings = append(warnings, "KIMI_DISABLED: "+err.Error())
		}
	}
	if v := lookupAny(lookup, "KIMI_BASE_URL", "KIMIBURN_BASE_URL"); v != "" {
		s.Kimi.BaseURL = v
	}
	if d, err := parseInterval(lookupAny(lookup, "KIMI_REFRESH_INTERVAL", "KIMIBURN_REFRESH_INTERVAL")); err != nil {
		warnings = append(warnings, "KIMI_REFRESH_INTERVAL: "+err.Error())
	} else if d != nil {
		s.Kimi.RefreshInterval = *d
	}
	if v := lookupAny(lookup, "KIMI_KEYRING", "KIMIBURN_KEYRING"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			s.Kimi.Keyring = b
		} else {
			warnings = append(warnings, "KIMI_KEYRING: "+err.Error())
		}
	}
	if v := lookupAny(lookup, "KIMI_THEME", "KIMIBURN_THEME"); v != "" {
		s.Kimi.Theme = v
	}
	if v := lookupAny(lookup, "KIMI_COLOR", "KIMIBURN_COLOR"); v != "" {
		s.Kimi.Color = v
	}

	if d, err := parseInterval(lookupAny(lookup, "OPENROUTER_REFRESH_INTERVAL", "ROUTEBURN_REFRESH_INTERVAL")); err != nil {
		warnings = append(warnings, "OPENROUTER_REFRESH_INTERVAL: "+err.Error())
	} else if d != nil {
		s.OpenRouter.RefreshInterval = *d
	}
	if v := lookupAny(lookup, "OPENROUTER_KEYRING", "ROUTEBURN_KEYRING"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			s.OpenRouter.Keyring = b
		} else {
			warnings = append(warnings, "OPENROUTER_KEYRING: "+err.Error())
		}
	}
	if v := lookupAny(lookup, "OPENROUTER_THEME", "ROUTEBURN_THEME"); v != "" {
		s.OpenRouter.Theme = v
	}
	if v := lookupAny(lookup, "OPENROUTER_COLOR", "ROUTEBURN_COLOR"); v != "" {
		s.OpenRouter.Color = v
	}

	warnings = append(warnings, s.clampIntervals()...)
	return s, warnings
}

// clampIntervals enforces the floor and a non-negative value, mirroring the
// siblings' validation while keeping the dashboard usable.
func (s *Settings) clampIntervals() []string {
	var warnings []string
	clamp := func(name string, d time.Duration) time.Duration {
		if d < 0 {
			warnings = append(warnings, name+" was negative; automatic refresh disabled")
			return 0
		}
		if d > 0 && d < MinRefreshInterval {
			warnings = append(warnings, fmt.Sprintf("%s was below %s; raised to the minimum", name, MinRefreshInterval))
			return MinRefreshInterval
		}
		return d
	}
	s.Kimi.RefreshInterval = clamp("Kimi Code refresh_interval", s.Kimi.RefreshInterval)
	s.OpenRouter.RefreshInterval = clamp("OpenRouter refresh_interval", s.OpenRouter.RefreshInterval)
	return warnings
}

// Apply layers explicit flags on top of the resolved settings.
func (s Settings) Apply(o Overrides) Settings {
	if o.RefreshInterval != nil {
		s.Kimi.RefreshInterval = *o.RefreshInterval
		s.OpenRouter.RefreshInterval = *o.RefreshInterval
	}
	if o.NoColor {
		s.Kimi.Color = "never"
		s.OpenRouter.Color = "never"
	}
	return s
}

// ColorsEnabled reports whether any colour should be emitted. NO_COLOR and an
// explicit --no-color both disable it.
func (s Settings) ColorsEnabled() bool {
	if _, off := os.LookupEnv("NO_COLOR"); off {
		return false
	}
	return s.Kimi.Color != "never" || s.OpenRouter.Color != "never"
}

// Theme resolves the palette preference. A theme both providers agree on is
// honoured; otherwise the terminal's own background decides.
func (s Settings) Theme() string {
	pick := func(t string) string {
		switch t {
		case "dark", "light":
			return t
		default:
			return "auto"
		}
	}
	kimiTheme, orTheme := pick(s.Kimi.Theme), pick(s.OpenRouter.Theme)
	if kimiTheme == orTheme {
		return kimiTheme
	}
	return "auto"
}

func parseInterval(v string) (*time.Duration, error) {
	if v == "" {
		return nil, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// firstExisting returns the first path that exists, or "" when none do, so a
// caller can prefer the current location and fall back to the legacy one
// without treating a missing file as an error.
func firstExisting(paths ...string) string {
	for _, p := range paths {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// readYAML decodes the first document of path into dst. A missing file leaves
// dst untouched. Unknown keys are ignored.
func readYAML(path string, dst any) error {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read %s: %w", path, err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(dst); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}
