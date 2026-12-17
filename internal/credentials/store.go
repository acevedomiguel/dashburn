package credentials

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
)

// Service names and accounts owned by the sibling applications. The generic
// names match the sibling applications after their rename; the legacy names are
// read only as a fallback so an existing keyring entry keeps working.
const (
	KimiService       = "burnblocks/kimi"
	KimiServiceLegacy = "kimiburn"
	KimiAccount       = "token"

	OpenRouterService           = "burnblocks/openrouter"
	OpenRouterServiceLegacy     = "routeburn"
	OpenRouterManagementAccount = "management"
	OpenRouterAPIKeyAccount     = "api-key"
)

// Environment variables credentials are read from. The generic name wins when
// both it and the legacy name are set; the legacy name keeps working so an
// existing setup does not break on upgrade.
const (
	EnvKimiToken     = "KIMI_TOKEN"
	EnvManagementKey = "OPENROUTER_MANAGEMENT_KEY"
	EnvAPIKey        = "OPENROUTER_API_KEY"

	EnvKimiTokenLegacy     = "KIMIBURN_TOKEN"
	EnvManagementKeyLegacy = "ROUTEBURN_MANAGEMENT_KEY"
	EnvAPIKeyLegacy        = "ROUTEBURN_API_KEY"
)

// Sentinel errors surfaced by the credential store.
var (
	ErrInsecurePermissions = errors.New("credentials: the credential file must be readable only by its owner (0600)")
)

// Options configures a Store. Tests inject a fake keyring and temp paths.
type Options struct {
	Keyring Keyring
	// KimiKeyringEnabled and OpenRouterKeyringEnabled mirror each sibling's
	// own `keyring` setting, so a provider whose keyring is disabled never
	// consults it.
	KimiKeyringEnabled       bool
	OpenRouterKeyringEnabled bool
	// KimiDisabled skips the Kimi Code credential lookup entirely, so a
	// disabled provider never touches the keyring or filesystem.
	KimiDisabled bool

	KimiTokenFile                  string
	KimiLegacyTokenFile            string
	OpenRouterManagementFile       string
	OpenRouterLegacyManagementFile string
	OpenRouterAPIKeyFile           string
	OpenRouterLegacyAPIKeyFile     string
	Env                            map[string]string
}

// Store resolves credentials from the same surfaces the sibling applications
// use. It only reads: it has no Save or Logout.
type Store struct {
	keyring                  Keyring
	kimiKeyringEnabled       bool
	openRouterKeyringEnabled bool
	kimiDisabled             bool

	kimiTokenFile          string
	kimiLegacyTokenFile    string
	orManagementFile       string
	orLegacyManagementFile string
	orAPIKeyFile           string
	orLegacyAPIKeyFile     string

	// env overrides the process environment; nil means os.Getenv.
	env map[string]string
}

// NewStore builds a store from explicit options.
func NewStore(opts Options) *Store {
	return &Store{
		keyring:                  opts.Keyring,
		kimiKeyringEnabled:       opts.KimiKeyringEnabled && opts.Keyring != nil,
		openRouterKeyringEnabled: opts.OpenRouterKeyringEnabled && opts.Keyring != nil,
		kimiDisabled:             opts.KimiDisabled,
		kimiTokenFile:            opts.KimiTokenFile,
		kimiLegacyTokenFile:      opts.KimiLegacyTokenFile,
		orManagementFile:         opts.OpenRouterManagementFile,
		orLegacyManagementFile:   opts.OpenRouterLegacyManagementFile,
		orAPIKeyFile:             opts.OpenRouterAPIKeyFile,
		orLegacyAPIKeyFile:       opts.OpenRouterLegacyAPIKeyFile,
		env:                      opts.Env,
	}
}

// Creds is the resolved credential set. An empty value means the provider is
// not configured through any of the surfaces DashBurn consults.
type Creds struct {
	KimiToken     string
	ManagementKey string
	APIKey        string
}

// HasKimi reports whether a Kimi Code token is available.
func (c Creds) HasKimi() bool { return strings.TrimSpace(c.KimiToken) != "" }

// HasOpenRouter reports whether an OpenRouter management key is available.
func (c Creds) HasOpenRouter() bool { return strings.TrimSpace(c.ManagementKey) != "" }

// Secrets lists every non-empty secret, for the redactor.
func (c Creds) Secrets() []string {
	var out []string
	for _, v := range []string{c.KimiToken, c.ManagementKey, c.APIKey} {
		if t := strings.TrimSpace(v); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// Resolve returns every credential the process can use right now. A missing
// credential is not an error here; callers decide how to react.
func (s *Store) Resolve(ctx context.Context) (Creds, error) {
	if err := ctx.Err(); err != nil {
		return Creds{}, err
	}

	var kimi string
	if !s.kimiDisabled {
		var err error
		kimi, err = s.resolve(ctx, []string{EnvKimiToken, EnvKimiTokenLegacy}, s.kimiKeyringEnabled, KimiService, KimiServiceLegacy, KimiAccount, s.kimiTokenFile, s.kimiLegacyTokenFile)
		if err != nil {
			return Creds{}, err
		}
	}
	management, err := s.resolve(ctx, []string{EnvManagementKey, EnvManagementKeyLegacy}, s.openRouterKeyringEnabled, OpenRouterService, OpenRouterServiceLegacy, OpenRouterManagementAccount, s.orManagementFile, s.orLegacyManagementFile)
	if err != nil {
		return Creds{}, err
	}
	apiKey, err := s.resolve(ctx, []string{EnvAPIKey, EnvAPIKeyLegacy}, s.openRouterKeyringEnabled, OpenRouterService, OpenRouterServiceLegacy, OpenRouterAPIKeyAccount, s.orAPIKeyFile, s.orLegacyAPIKeyFile)
	if err != nil {
		return Creds{}, err
	}
	return Creds{KimiToken: kimi, ManagementKey: management, APIKey: apiKey}, nil
}

// resolve reads one slot in the same order the sibling applications use:
// environment, generic keyring, generic file, legacy keyring, legacy file. The
// generic location always wins; the legacy one only keeps an existing setup
// working after the rename. A slot whose environment variable is set never
// touches the keyring or the filesystem.
func (s *Store) resolve(ctx context.Context, envNames []string, keyringEnabled bool, service, legacyService, account, file, legacyFile string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	for _, name := range envNames {
		if v := s.lookupEnv(name); v != "" {
			return v, nil
		}
	}
	if v := s.fromKeyring(keyringEnabled, service, account); v != "" {
		return v, nil
	}
	v, err := readSecretFile(file)
	if err != nil || v != "" {
		return v, err
	}
	if v := s.fromKeyring(keyringEnabled, legacyService, account); v != "" {
		return v, nil
	}
	return readSecretFile(legacyFile)
}

// fromKeyring returns the trimmed secret stored under service, or "" when the
// keyring is disabled, unreachable, or holds nothing.
func (s *Store) fromKeyring(enabled bool, service, account string) string {
	if !enabled {
		return ""
	}
	v, err := s.keyring.Get(service, account)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(v)
}

func (s *Store) lookupEnv(key string) string {
	if s.env != nil {
		return strings.TrimSpace(s.env[key])
	}
	return strings.TrimSpace(os.Getenv(key))
}

// readSecretFile enforces 0600 (no group or world access) before reading. A
// missing file is not an error.
func readSecretFile(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("credentials: inspect %s: %w", path, err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("credentials: %s is a directory", path)
	}
	// Windows reports 0666 for every file, so the group/world check would reject
	// the fallback unconditionally. There the file's protection comes from the
	// per-user profile ACL it lives in.
	if PermissionsAreEnforced {
		if perm := info.Mode().Perm(); perm&0o077 != 0 {
			return "", ErrInsecurePermissions
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("credentials: read %s: %w", path, err)
	}
	return strings.TrimSpace(string(data)), nil
}
