package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Paths holds every sibling location DashBurn reads. DashBurn never writes
// these files: it reads only the configuration and credentials the sibling
// applications already own.
//
// Each provider has a current (generic) location and a legacy location. The
// legacy fields are read only as a fallback, so an existing configuration and
// credential keep working after the rename; nothing is ever written there.
type Paths struct {
	KimiConfigDir  string
	KimiConfigFile string
	KimiTokenFile  string

	KimiLegacyConfigDir  string
	KimiLegacyConfigFile string
	KimiLegacyTokenFile  string

	OpenRouterConfigDir  string
	OpenRouterConfigFile string
	OpenRouterManageFile string
	OpenRouterAPIKeyFile string

	OpenRouterLegacyConfigDir  string
	OpenRouterLegacyConfigFile string
	OpenRouterLegacyManageFile string
	OpenRouterLegacyAPIKeyFile string
}

// DefaultPaths resolves the two sibling configuration directories the same way
// each application resolves its own, including their different XDG handling.
func DefaultPaths() (Paths, error) {
	kimiBase, err := kimiConfigBase()
	if err != nil {
		return Paths{}, fmt.Errorf("config: resolve user config dir: %w", err)
	}
	orBase, err := openRouterConfigBase()
	if err != nil {
		return Paths{}, fmt.Errorf("config: resolve user config dir: %w", err)
	}

	// The generic directory names match the sibling applications after their
	// rename. The legacy names are kept only as a read-only fallback.
	kimiDir := filepath.Join(kimiBase, "burnblocks", "kimi")
	kimiLegacyDir := filepath.Join(kimiBase, "kimiburn")
	orDir := filepath.Join(orBase, "burnblocks", "openrouter")
	orLegacyDir := filepath.Join(orBase, "routeburn")

	return Paths{
		KimiConfigDir:  kimiDir,
		KimiConfigFile: filepath.Join(kimiDir, "config.yaml"),
		KimiTokenFile:  filepath.Join(kimiDir, "token"),

		KimiLegacyConfigDir:  kimiLegacyDir,
		KimiLegacyConfigFile: filepath.Join(kimiLegacyDir, "config.yaml"),
		KimiLegacyTokenFile:  filepath.Join(kimiLegacyDir, "token"),

		OpenRouterConfigDir:  orDir,
		OpenRouterConfigFile: filepath.Join(orDir, "config.yaml"),
		OpenRouterManageFile: filepath.Join(orDir, "management-token"),
		OpenRouterAPIKeyFile: filepath.Join(orDir, "api-key"),

		OpenRouterLegacyConfigDir:  orLegacyDir,
		OpenRouterLegacyConfigFile: filepath.Join(orLegacyDir, "config.yaml"),
		OpenRouterLegacyManageFile: filepath.Join(orLegacyDir, "management-token"),
		OpenRouterLegacyAPIKeyFile: filepath.Join(orLegacyDir, "api-key"),
	}, nil
}

const xdgConfigHome = "XDG_CONFIG_HOME"

// kimiConfigBase follows the usual XDG resolution: an absolute XDG override
// wins, and otherwise the platform default is used. On macOS the platform
// default ignores XDG, which is why the override is suppressed while the
// fallback runs: a relative value must not make the resolved path depend on the
// process working directory.
func kimiConfigBase() (string, error) {
	v := strings.TrimSpace(os.Getenv(xdgConfigHome))
	if v != "" && filepath.IsAbs(v) {
		return v, nil
	}

	set := false
	if _, ok := os.LookupEnv(xdgConfigHome); ok {
		set = true
		if err := os.Unsetenv(xdgConfigHome); err != nil {
			return "", err
		}
	}
	defer func() {
		if set {
			_ = os.Setenv(xdgConfigHome, v)
		}
	}()
	return os.UserConfigDir()
}

// openRouterConfigBase follows the usual XDG resolution: any non-empty XDG
// override wins, otherwise the platform default is used.
func openRouterConfigBase() (string, error) {
	if v := strings.TrimSpace(os.Getenv(xdgConfigHome)); v != "" {
		return v, nil
	}
	return os.UserConfigDir()
}
