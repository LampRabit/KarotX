// Package secrets stores sensitive values in the OS keychain
// (Windows Credential Manager, macOS Keychain, Secret Service on Linux).
//
// Where there is no keychain (Linux without Secret Service: WSL, servers, CI
// runners, minimal desktops), values go to a key file that only the user can
// read (0600) next to the workspace file instead, so KarotX still starts.
// The keychain is always tried first.
package secrets

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/zalando/go-keyring"
)

const service = "karotx"

// FileName is the fallback key file's name inside the directory given to UseFileIn.
const FileName = "karotx.keys"

// ErrNotFound is returned when no secret exists for the key.
var ErrNotFound = errors.New("secret not found in OS keychain")

// The keyring calls are variables so tests can stand in for a missing keychain.
var (
	kGet    = keyring.Get
	kSet    = keyring.Set
	kDelete = keyring.Delete
)

var (
	mu       sync.Mutex
	filePath string // empty: no fallback, keychain errors are returned
	noChain  bool   // the keychain failed once; skip it for the rest of the run
)

// UseFileIn turns on the key-file fallback, with the file kept in dir
// (the workspace file's folder).
func UseFileIn(dir string) {
	mu.Lock()
	defer mu.Unlock()
	filePath = filepath.Join(dir, FileName)
}

// UsingFile reports whether this run has fallen back to the key file.
func UsingFile() bool {
	mu.Lock()
	defer mu.Unlock()
	return noChain && filePath != ""
}

// unavailable decides whether a keychain error means "no keychain here"
// (anything but a missing entry), and remembers it when there is a fallback.
func unavailable(err error) bool {
	if err == nil || errors.Is(err, keyring.ErrNotFound) || filePath == "" {
		return false
	}
	noChain = true
	return true
}

func Get(key string) (string, error) {
	mu.Lock()
	defer mu.Unlock()
	if !noChain {
		v, err := kGet(service, key)
		if err == nil {
			return v, nil
		}
		if !errors.Is(err, keyring.ErrNotFound) && !unavailable(err) {
			return "", err
		}
	}
	// Also when the keychain works but lacks the entry: it may have been
	// written to the file in a run that had no keychain.
	if filePath == "" {
		return "", ErrNotFound
	}
	m, err := readFile()
	if err != nil {
		return "", err
	}
	if v, ok := m[key]; ok {
		return v, nil
	}
	return "", ErrNotFound
}

func Set(key, value string) error {
	mu.Lock()
	defer mu.Unlock()
	if !noChain {
		err := kSet(service, key, value)
		if !unavailable(err) {
			return err
		}
	}
	m, err := readFile()
	if err != nil {
		return err
	}
	m[key] = value
	return writeFile(m)
}

func Delete(key string) error {
	mu.Lock()
	defer mu.Unlock()
	if !noChain {
		err := kDelete(service, key)
		if err != nil && !errors.Is(err, keyring.ErrNotFound) && !unavailable(err) {
			return err
		}
	}
	if filePath == "" {
		return nil
	}
	m, err := readFile()
	if err != nil {
		return err
	}
	if _, ok := m[key]; !ok {
		return nil
	}
	delete(m, key)
	return writeFile(m)
}

func readFile() (map[string]string, error) {
	m := map[string]string{}
	data, err := os.ReadFile(filePath)
	if errors.Is(err, os.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%s is corrupt: %w", filePath, err)
	}
	return m, nil
}

// writeFile replaces the key file through a temporary file readable only by
// the user (0600; on Windows the folder's ACL applies, and Windows always has
// Credential Manager anyway).
func writeFile(m map[string]string) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	tmp := filePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filePath)
}
