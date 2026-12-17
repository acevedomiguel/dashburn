package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/acevedomiguel/burnblocks/kimi"
)

func writeFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func TestLoadDefaultsWhenFilesAreMissing(t *testing.T) {
	dir := t.TempDir()
	paths := Paths{
		KimiConfigFile:       filepath.Join(dir, "kimi.yaml"),
		OpenRouterConfigFile: filepath.Join(dir, "openrouter.yaml"),
	}
	settings, warnings := Load(paths, map[string]string{})
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if settings.Kimi.BaseURL != kimi.DefaultBaseURL {
		t.Errorf("default base URL = %q", settings.Kimi.BaseURL)
	}
	if settings.Kimi.RefreshInterval != DefaultRefreshInterval {
		t.Errorf("default Kimi interval = %s", settings.Kimi.RefreshInterval)
	}
	if !settings.Kimi.Keyring || !settings.OpenRouter.Keyring {
		t.Error("keyring should default to enabled")
	}
	if !settings.Kimi.Enabled {
		t.Error("Kimi should default to enabled")
	}
}

func TestLoadReadsSiblingFiles(t *testing.T) {
	dir := t.TempDir()
	kimiFile := writeFile(t, dir, "kimi.yaml", "version: 1\nrefresh_interval: 45s\nbase_url: https://api.kimi.ai/coding/v1\nkeyring: false\n")
	orFile := writeFile(t, dir, "openrouter.yaml", "version: 1\nrefresh_interval: 15s\n")

	settings, warnings := Load(Paths{KimiConfigFile: kimiFile, OpenRouterConfigFile: orFile}, map[string]string{})
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if settings.Kimi.BaseURL != kimi.OverseasBaseURL {
		t.Errorf("base URL = %q", settings.Kimi.BaseURL)
	}
	if settings.Kimi.RefreshInterval != 45*time.Second {
		t.Errorf("Kimi interval = %s", settings.Kimi.RefreshInterval)
	}
	if settings.Kimi.Keyring {
		t.Error("the Kimi Code keyring should be disabled")
	}
	if settings.OpenRouter.RefreshInterval != 15*time.Second {
		t.Errorf("OpenRouter interval = %s", settings.OpenRouter.RefreshInterval)
	}
}

func TestLoadEnvOverridesFile(t *testing.T) {
	dir := t.TempDir()
	kimiFile := writeFile(t, dir, "kimi.yaml", "version: 1\nrefresh_interval: 45s\n")
	env := map[string]string{
		"KIMIBURN_REFRESH_INTERVAL": "90s",
		"KIMIBURN_KEYRING":          "false",
	}
	settings, warnings := Load(Paths{KimiConfigFile: kimiFile}, env)
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if settings.Kimi.RefreshInterval != 90*time.Second {
		t.Errorf("interval = %s, want 90s", settings.Kimi.RefreshInterval)
	}
	if settings.Kimi.Keyring {
		t.Error("keyring should be disabled by the environment")
	}
}

func TestLoadClampsIntervals(t *testing.T) {
	dir := t.TempDir()
	kimiFile := writeFile(t, dir, "kimi.yaml", "version: 1\nrefresh_interval: 2s\n")
	settings, warnings := Load(Paths{KimiConfigFile: kimiFile}, map[string]string{})
	if settings.Kimi.RefreshInterval != MinRefreshInterval {
		t.Errorf("interval = %s, want %s", settings.Kimi.RefreshInterval, MinRefreshInterval)
	}
	if len(warnings) == 0 {
		t.Error("expected a clamp warning")
	}
}

func TestLoadMalformedFileWarnsAndDefaults(t *testing.T) {
	dir := t.TempDir()
	bad := writeFile(t, dir, "kimi.yaml", "version: [this is not valid\n")
	settings, warnings := Load(Paths{KimiConfigFile: bad}, map[string]string{})
	if len(warnings) == 0 {
		t.Fatal("expected a parse warning")
	}
	if settings.Kimi.RefreshInterval != DefaultRefreshInterval {
		t.Errorf("interval = %s, want the default", settings.Kimi.RefreshInterval)
	}
}

func TestApplyOverrides(t *testing.T) {
	settings := Settings{Kimi: DefaultKimi(), OpenRouter: DefaultOpenRouter()}
	interval := 12 * time.Second
	settings = settings.Apply(Overrides{RefreshInterval: &interval, NoColor: true})
	if settings.Kimi.RefreshInterval != 12*time.Second || settings.OpenRouter.RefreshInterval != 12*time.Second {
		t.Errorf("refresh override not applied: %s/%s", settings.Kimi.RefreshInterval, settings.OpenRouter.RefreshInterval)
	}
	if settings.ColorsEnabled() {
		t.Error("--no-color should disable colours")
	}
}

func TestThemeAgreement(t *testing.T) {
	settings := Settings{Kimi: DefaultKimi(), OpenRouter: DefaultOpenRouter()}
	if got := settings.Theme(); got != "auto" {
		t.Errorf("theme = %q, want auto", got)
	}
	settings.Kimi.Theme = "dark"
	settings.OpenRouter.Theme = "dark"
	if got := settings.Theme(); got != "dark" {
		t.Errorf("theme = %q, want dark", got)
	}
	settings.OpenRouter.Theme = "light"
	if got := settings.Theme(); got != "auto" {
		t.Errorf("theme = %q, want auto when the providers disagree", got)
	}
}

func TestColorsEnabledHonoursNoColorEnv(t *testing.T) {
	settings := Settings{Kimi: DefaultKimi(), OpenRouter: DefaultOpenRouter()}
	t.Setenv("NO_COLOR", "1")
	if settings.ColorsEnabled() {
		t.Error("NO_COLOR should disable colours")
	}
}

// The generic config file is the documented location; the legacy file is read
// only when the generic one is absent, so an existing setup keeps working.
func TestLoadPrefersTheGenericConfigFile(t *testing.T) {
	dir := t.TempDir()
	generic := writeFile(t, dir, "config.yaml", "version: 1\nrefresh_interval: 45s\n")
	legacy := writeFile(t, dir, "legacy.yaml", "version: 1\nrefresh_interval: 90s\n")

	settings, warnings := Load(Paths{KimiConfigFile: generic, KimiLegacyConfigFile: legacy}, map[string]string{})
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if settings.Kimi.RefreshInterval != 45*time.Second {
		t.Errorf("interval = %s, want 45s from the generic file", settings.Kimi.RefreshInterval)
	}
}

func TestLoadFallsBackToTheLegacyConfigFile(t *testing.T) {
	dir := t.TempDir()
	legacy := writeFile(t, dir, "legacy.yaml", "version: 1\nrefresh_interval: 90s\n")

	settings, warnings := Load(Paths{
		KimiConfigFile:       filepath.Join(dir, "absent-config.yaml"),
		KimiLegacyConfigFile: legacy,
	}, map[string]string{})
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if settings.Kimi.RefreshInterval != 90*time.Second {
		t.Errorf("interval = %s, want 90s from the legacy file", settings.Kimi.RefreshInterval)
	}
}

// End to end through the real DefaultPaths: a configuration that only exists in
// the legacy location is still found after the rename.
func TestLoadReadsTheLegacyLocationThroughDefaultPaths(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)

	legacyDir := filepath.Join(configHome, "kimiburn")
	if err := os.MkdirAll(legacyDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "config.yaml"), []byte("version: 1\nrefresh_interval: 90s\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	paths, err := DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	settings, warnings := Load(paths, map[string]string{})
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if settings.Kimi.RefreshInterval != 90*time.Second {
		t.Errorf("interval = %s, want 90s from the legacy location", settings.Kimi.RefreshInterval)
	}
}

func TestKimiCanBeDisabledInTheConfig(t *testing.T) {
	dir := t.TempDir()
	kimiFile := writeFile(t, dir, "kimi.yaml", "version: 1\nenabled: false\n")
	settings, warnings := Load(Paths{KimiConfigFile: kimiFile}, map[string]string{})
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if settings.Kimi.Enabled {
		t.Error("enabled: false should disable Kimi")
	}
}

func TestKimiDisabledEnvWinsOverTheConfig(t *testing.T) {
	dir := t.TempDir()
	enabledFile := writeFile(t, dir, "enabled.yaml", "version: 1\nenabled: true\n")
	disabledFile := writeFile(t, dir, "disabled.yaml", "version: 1\nenabled: false\n")

	settings, warnings := Load(Paths{KimiConfigFile: enabledFile}, map[string]string{
		"KIMI_DISABLED": "1",
	})
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if settings.Kimi.Enabled {
		t.Error("KIMI_DISABLED=1 should disable Kimi even when the config enables it")
	}

	settings, warnings = Load(Paths{KimiConfigFile: disabledFile}, map[string]string{
		"KIMI_DISABLED": "false",
	})
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if !settings.Kimi.Enabled {
		t.Error("KIMI_DISABLED=false should re-enable Kimi")
	}

	settings, warnings = Load(Paths{KimiConfigFile: disabledFile}, map[string]string{
		"KIMIBURN_DISABLED": "true",
	})
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if settings.Kimi.Enabled {
		t.Error("the legacy KIMIBURN_DISABLED should disable Kimi")
	}
}

func TestKimiDisabledInvalidValueWarns(t *testing.T) {
	dir := t.TempDir()
	kimiFile := writeFile(t, dir, "kimi.yaml", "version: 1\nenabled: false\n")
	settings, warnings := Load(Paths{KimiConfigFile: kimiFile}, map[string]string{
		"KIMI_DISABLED": "maybe",
	})
	if len(warnings) == 0 || !strings.Contains(warnings[0], "KIMI_DISABLED") {
		t.Fatalf("warnings = %v, want a KIMI_DISABLED warning", warnings)
	}
	if settings.Kimi.Enabled {
		t.Error("an invalid value should leave the config setting intact")
	}
}
