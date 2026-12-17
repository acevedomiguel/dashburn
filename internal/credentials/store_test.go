package credentials

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// fakeKeyring is an in-memory Keyring for tests.
type fakeKeyring struct {
	values map[string]string
	err    error
}

func (f fakeKeyring) Get(service, user string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	if v, ok := f.values[service+"/"+user]; ok {
		return v, nil
	}
	return "", errors.New("not found")
}

func TestResolvePrefersEnvironment(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "token")
	if err := os.WriteFile(file, []byte("from-file"), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewStore(Options{
		Keyring:            fakeKeyring{values: map[string]string{KimiService + "/" + KimiAccount: "from-keyring"}},
		KimiKeyringEnabled: true,
		KimiTokenFile:      file,
		Env:                map[string]string{EnvKimiToken: "from-env"},
	})
	creds, err := store.Resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.KimiToken != "from-env" {
		t.Fatalf("KimiToken = %q, want from-env", creds.KimiToken)
	}
}

func TestResolveFallsBackToKeyringThenFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "token")
	if err := os.WriteFile(file, []byte("from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	store := NewStore(Options{
		Keyring:            fakeKeyring{values: map[string]string{KimiService + "/" + KimiAccount: "from-keyring"}},
		KimiKeyringEnabled: true,
		KimiTokenFile:      file,
		Env:                map[string]string{},
	})
	creds, err := store.Resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.KimiToken != "from-keyring" {
		t.Fatalf("KimiToken = %q, want from-keyring", creds.KimiToken)
	}

	// With the keyring disabled, the 0600 file wins.
	store = NewStore(Options{
		Keyring:            fakeKeyring{values: map[string]string{KimiService + "/" + KimiAccount: "from-keyring"}},
		KimiKeyringEnabled: false,
		KimiTokenFile:      file,
		Env:                map[string]string{},
	})
	creds, err = store.Resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.KimiToken != "from-file" {
		t.Fatalf("KimiToken = %q, want from-file", creds.KimiToken)
	}
}

func TestResolveRejectsInsecureFile(t *testing.T) {
	if !PermissionsAreEnforced {
		t.Skip("POSIX permission bits are not enforced on this platform")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "token")
	if err := os.WriteFile(file, []byte("wide-open"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}
	store := NewStore(Options{
		KimiKeyringEnabled: false,
		KimiTokenFile:      file,
		Env:                map[string]string{},
	})
	if _, err := store.Resolve(context.Background()); !errors.Is(err, ErrInsecurePermissions) {
		t.Fatalf("err = %v, want ErrInsecurePermissions", err)
	}
}

func TestResolveMissingEverythingIsNotAnError(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(Options{
		KimiTokenFile:            filepath.Join(dir, "absent-token"),
		OpenRouterManagementFile: filepath.Join(dir, "absent-management"),
		OpenRouterAPIKeyFile:     filepath.Join(dir, "absent-api-key"),
		Env:                      map[string]string{},
	})
	creds, err := store.Resolve(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if creds.HasKimi() || creds.HasOpenRouter() {
		t.Fatalf("expected no credentials, got %+v", creds)
	}
}

func TestResolveOpenRouterSlots(t *testing.T) {
	store := NewStore(Options{
		OpenRouterKeyringEnabled: false,
		Env: map[string]string{
			EnvManagementKey: "mgmt",
			EnvAPIKey:        "compat-key",
		},
	})
	creds, err := store.Resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.ManagementKey != "mgmt" {
		t.Errorf("ManagementKey = %q", creds.ManagementKey)
	}
	if creds.APIKey != "compat-key" {
		t.Errorf("APIKey = %q, want the API key slot filled", creds.APIKey)
	}
	if !creds.HasOpenRouter() {
		t.Error("HasOpenRouter should be true")
	}
}

func TestSecretsListsEveryConfiguredValue(t *testing.T) {
	creds := Creds{KimiToken: "a", ManagementKey: "b", APIKey: ""}
	secrets := creds.Secrets()
	if len(secrets) != 2 {
		t.Fatalf("Secrets() = %v, want 2 non-empty values", secrets)
	}
}

func TestRedactorScrubsConfiguredSecret(t *testing.T) {
	// Deliberately not an sk-or-v1- shaped value: the CI credential scan
	// rejects that shape, and the redactor's literal match needs no realism.
	const secret = "or-test-secret-9f2c1a4b"
	r := NewRedactor(secret)
	got := r.Redact("request failed with Authorization: Bearer " + secret)
	if got == "" || contains(got, "9f2c1a4b") {
		t.Fatalf("secret was not redacted: %q", got)
	}
}

func TestRedactScrubsGenericKeyShape(t *testing.T) {
	got := Redact("using sk-abc123def456 with Bearer tok_abcdef")
	if contains(got, "sk-abc123def456") {
		t.Fatalf("generic sk- key was not redacted: %q", got)
	}
	if contains(got, "tok_abcdef") {
		t.Fatalf("generic bearer token was not redacted: %q", got)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// The generic variables are the documented ones, and the legacy names keep
// working so an existing setup does not break on upgrade.
func TestResolvePrefersTheGenericVariables(t *testing.T) {
	store := NewStore(Options{Env: map[string]string{
		EnvKimiToken:           "generic-kimi",
		EnvKimiTokenLegacy:     "legacy-kimi",
		EnvManagementKey:       "generic-management",
		EnvManagementKeyLegacy: "legacy-management",
	}})

	creds, err := store.Resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.KimiToken != "generic-kimi" {
		t.Errorf("KimiToken = %q, want the generic variable to win", creds.KimiToken)
	}
	if creds.ManagementKey != "generic-management" {
		t.Errorf("ManagementKey = %q, want the generic variable to win", creds.ManagementKey)
	}
}

func TestResolveFallsBackToTheLegacyVariables(t *testing.T) {
	store := NewStore(Options{Env: map[string]string{
		EnvKimiTokenLegacy:     "legacy-kimi",
		EnvManagementKeyLegacy: "legacy-management",
	}})

	creds, err := store.Resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.KimiToken != "legacy-kimi" {
		t.Errorf("KimiToken = %q, want the legacy variable to keep working", creds.KimiToken)
	}
	if creds.ManagementKey != "legacy-management" {
		t.Errorf("ManagementKey = %q, want the legacy variable to keep working", creds.ManagementKey)
	}
}

// The generic keyring service is the documented one; the legacy service keeps
// working so an existing keyring entry is still found after the rename.
func TestResolvePrefersTheGenericKeyringService(t *testing.T) {
	store := NewStore(Options{
		Keyring: fakeKeyring{values: map[string]string{
			KimiService + "/" + KimiAccount:       "generic",
			KimiServiceLegacy + "/" + KimiAccount: "legacy",
		}},
		KimiKeyringEnabled: true,
		Env:                map[string]string{},
	})

	creds, err := store.Resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.KimiToken != "generic" {
		t.Fatalf("KimiToken = %q, want the generic service to win", creds.KimiToken)
	}
}

func TestResolveFallsBackToTheLegacyKeyringService(t *testing.T) {
	store := NewStore(Options{
		Keyring: fakeKeyring{values: map[string]string{
			KimiServiceLegacy + "/" + KimiAccount: "legacy",
		}},
		KimiKeyringEnabled: true,
		Env:                map[string]string{},
	})

	creds, err := store.Resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.KimiToken != "legacy" {
		t.Fatalf("KimiToken = %q, want the legacy service to keep working", creds.KimiToken)
	}
}

func TestResolvePrefersTheGenericFileOverTheLegacyFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "token")
	legacy := filepath.Join(dir, "legacy-token")
	if err := os.WriteFile(file, []byte("from-new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("from-legacy"), 0o600); err != nil {
		t.Fatal(err)
	}

	store := NewStore(Options{
		KimiKeyringEnabled:  false,
		KimiTokenFile:       file,
		KimiLegacyTokenFile: legacy,
		Env:                 map[string]string{},
	})
	creds, err := store.Resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.KimiToken != "from-new" {
		t.Fatalf("KimiToken = %q, want the generic file to win", creds.KimiToken)
	}
}

func TestResolveFallsBackToTheLegacyFile(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "legacy-token")
	if err := os.WriteFile(legacy, []byte("from-legacy"), 0o600); err != nil {
		t.Fatal(err)
	}

	store := NewStore(Options{
		KimiKeyringEnabled:  false,
		KimiTokenFile:       filepath.Join(dir, "absent-token"),
		KimiLegacyTokenFile: legacy,
		Env:                 map[string]string{},
	})
	creds, err := store.Resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.KimiToken != "from-legacy" {
		t.Fatalf("KimiToken = %q, want the legacy file to keep working", creds.KimiToken)
	}
}

func TestResolveRejectsInsecureLegacyFile(t *testing.T) {
	if !PermissionsAreEnforced {
		t.Skip("POSIX permission bits are not enforced on this platform")
	}
	dir := t.TempDir()
	legacy := filepath.Join(dir, "legacy-token")
	if err := os.WriteFile(legacy, []byte("wide-open"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(legacy, 0o644); err != nil {
		t.Fatal(err)
	}

	store := NewStore(Options{
		KimiKeyringEnabled:  false,
		KimiTokenFile:       filepath.Join(dir, "absent-token"),
		KimiLegacyTokenFile: legacy,
		Env:                 map[string]string{},
	})
	if _, err := store.Resolve(context.Background()); !errors.Is(err, ErrInsecurePermissions) {
		t.Fatalf("err = %v, want ErrInsecurePermissions", err)
	}
}

// The generic file outranks the legacy keyring, matching the sibling
// applications: the current location always wins over a previous one.
func TestResolvePrefersTheGenericFileOverTheLegacyKeyring(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "token")
	if err := os.WriteFile(file, []byte("from-generic-file"), 0o600); err != nil {
		t.Fatal(err)
	}

	store := NewStore(Options{
		Keyring: fakeKeyring{values: map[string]string{
			KimiServiceLegacy + "/" + KimiAccount: "from-legacy-keyring",
		}},
		KimiKeyringEnabled: true,
		KimiTokenFile:      file,
		Env:                map[string]string{},
	})
	creds, err := store.Resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.KimiToken != "from-generic-file" {
		t.Fatalf("KimiToken = %q, want the generic file to outrank the legacy keyring", creds.KimiToken)
	}
}

// The service strings must match the sibling applications exactly, or the two
// disagree about where a credential lives.
func TestServiceNameConstantsMatchTheSiblings(t *testing.T) {
	if KimiService != "burnblocks/kimi" {
		t.Errorf("KimiService = %q, want burnblocks/kimi", KimiService)
	}
	if KimiServiceLegacy != "kimiburn" {
		t.Errorf("KimiServiceLegacy = %q, want kimiburn", KimiServiceLegacy)
	}
	if OpenRouterService != "burnblocks/openrouter" {
		t.Errorf("OpenRouterService = %q, want burnblocks/openrouter", OpenRouterService)
	}
	if OpenRouterServiceLegacy != "routeburn" {
		t.Errorf("OpenRouterServiceLegacy = %q, want routeburn", OpenRouterServiceLegacy)
	}
	if KimiAccount != "token" {
		t.Errorf("KimiAccount = %q, want token", KimiAccount)
	}
	if OpenRouterManagementAccount != "management" {
		t.Errorf("OpenRouterManagementAccount = %q, want management", OpenRouterManagementAccount)
	}
	if OpenRouterAPIKeyAccount != "api-key" {
		t.Errorf("OpenRouterAPIKeyAccount = %q, want api-key", OpenRouterAPIKeyAccount)
	}
}

// A disabled Kimi provider must not consult the environment, keyring, or token
// file, and a file that would otherwise be refused must not error either.
func TestResolveSkipsKimiWhenDisabled(t *testing.T) {
	if !PermissionsAreEnforced {
		t.Skip("POSIX permission bits are not enforced on this platform")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "token")
	if err := os.WriteFile(file, []byte("wide-open"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}
	store := NewStore(Options{
		Keyring:            fakeKeyring{values: map[string]string{KimiService + "/" + KimiAccount: "from-keyring"}},
		KimiKeyringEnabled: true,
		KimiDisabled:       true,
		KimiTokenFile:      file,
		Env: map[string]string{
			EnvKimiToken:     "from-env",
			EnvManagementKey: "management",
		},
	})
	creds, err := store.Resolve(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if creds.KimiToken != "" {
		t.Errorf("KimiToken = %q, want empty when disabled", creds.KimiToken)
	}
	if creds.ManagementKey != "management" {
		t.Errorf("ManagementKey = %q, OpenRouter must still resolve", creds.ManagementKey)
	}
}
