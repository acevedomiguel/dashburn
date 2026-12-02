package config

import (
	"path/filepath"
	"testing"
)

// The generic directory names match the sibling applications after their
// rename; the legacy directories are resolved only as a read-only fallback.
func TestDefaultPathsUseGenericNamesWithLegacyFallback(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)

	p, err := DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}

	kimiDir := filepath.Join(configHome, "burnblocks", "kimi")
	if p.KimiConfigDir != kimiDir {
		t.Errorf("KimiConfigDir = %q, want %q", p.KimiConfigDir, kimiDir)
	}
	if want := filepath.Join(kimiDir, "config.yaml"); p.KimiConfigFile != want {
		t.Errorf("KimiConfigFile = %q, want %q", p.KimiConfigFile, want)
	}
	if want := filepath.Join(kimiDir, "token"); p.KimiTokenFile != want {
		t.Errorf("KimiTokenFile = %q, want %q", p.KimiTokenFile, want)
	}

	kimiLegacyDir := filepath.Join(configHome, "kimiburn")
	if p.KimiLegacyConfigDir != kimiLegacyDir {
		t.Errorf("KimiLegacyConfigDir = %q, want %q", p.KimiLegacyConfigDir, kimiLegacyDir)
	}
	if want := filepath.Join(kimiLegacyDir, "config.yaml"); p.KimiLegacyConfigFile != want {
		t.Errorf("KimiLegacyConfigFile = %q, want %q", p.KimiLegacyConfigFile, want)
	}
	if want := filepath.Join(kimiLegacyDir, "token"); p.KimiLegacyTokenFile != want {
		t.Errorf("KimiLegacyTokenFile = %q, want %q", p.KimiLegacyTokenFile, want)
	}

	orDir := filepath.Join(configHome, "burnblocks", "openrouter")
	if p.OpenRouterConfigDir != orDir {
		t.Errorf("OpenRouterConfigDir = %q, want %q", p.OpenRouterConfigDir, orDir)
	}
	if want := filepath.Join(orDir, "management-token"); p.OpenRouterManageFile != want {
		t.Errorf("OpenRouterManageFile = %q, want %q", p.OpenRouterManageFile, want)
	}
	if want := filepath.Join(orDir, "api-key"); p.OpenRouterAPIKeyFile != want {
		t.Errorf("OpenRouterAPIKeyFile = %q, want %q", p.OpenRouterAPIKeyFile, want)
	}

	orLegacyDir := filepath.Join(configHome, "routeburn")
	if p.OpenRouterLegacyConfigDir != orLegacyDir {
		t.Errorf("OpenRouterLegacyConfigDir = %q, want %q", p.OpenRouterLegacyConfigDir, orLegacyDir)
	}
	if want := filepath.Join(orLegacyDir, "config.yaml"); p.OpenRouterLegacyConfigFile != want {
		t.Errorf("OpenRouterLegacyConfigFile = %q, want %q", p.OpenRouterLegacyConfigFile, want)
	}
	if want := filepath.Join(orLegacyDir, "management-token"); p.OpenRouterLegacyManageFile != want {
		t.Errorf("OpenRouterLegacyManageFile = %q, want %q", p.OpenRouterLegacyManageFile, want)
	}
	if want := filepath.Join(orLegacyDir, "api-key"); p.OpenRouterLegacyAPIKeyFile != want {
		t.Errorf("OpenRouterLegacyAPIKeyFile = %q, want %q", p.OpenRouterLegacyAPIKeyFile, want)
	}
}
