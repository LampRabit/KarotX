package secrets

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/zalando/go-keyring"
)

// noKeychain stands in for a machine without Secret Service.
func noKeychain(t *testing.T) {
	t.Helper()
	gone := errors.New("The name org.freedesktop.secrets was not provided by any .service files")
	kGet = func(string, string) (string, error) { return "", gone }
	kSet = func(string, string, string) error { return gone }
	kDelete = func(string, string) error { return gone }
	t.Cleanup(func() {
		kGet, kSet, kDelete = keyring.Get, keyring.Set, keyring.Delete
		filePath, noChain = "", false
	})
}

func TestFallsBackToKeyFile(t *testing.T) {
	noKeychain(t)
	dir := t.TempDir()
	UseFileIn(dir)

	if err := Set("state:ab", "c2VjcmV0"); err != nil {
		t.Fatal(err)
	}
	if !UsingFile() {
		t.Fatal("expected the key file to be in use")
	}
	v, err := Get("state:ab")
	if err != nil || v != "c2VjcmV0" {
		t.Fatalf("got %q, %v", v, err)
	}
	if _, err := Get("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing key: %v", err)
	}
	path := filepath.Join(dir, FileName)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("key file mode %v, want 0600", info.Mode().Perm())
	}
	if err := Delete("state:ab"); err != nil {
		t.Fatal(err)
	}
	if _, err := Get("state:ab"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after delete: %v", err)
	}
}

func TestWithoutFallbackKeychainErrorsAreReturned(t *testing.T) {
	noKeychain(t)
	if err := Set("k", "v"); err == nil {
		t.Fatal("expected the keychain error")
	}
}

// A value written to the file while there was no keychain is still found
// once a keychain exists (it answers "not found").
func TestFileReadWhenKeychainLacksEntry(t *testing.T) {
	noKeychain(t)
	UseFileIn(t.TempDir())
	if err := Set("k", "v"); err != nil {
		t.Fatal(err)
	}
	noChain = false
	kGet = func(string, string) (string, error) { return "", keyring.ErrNotFound }
	if v, err := Get("k"); err != nil || v != "v" {
		t.Fatalf("got %q, %v", v, err)
	}
}
