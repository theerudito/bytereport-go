//go:build windows || linux || darwin

package ffi

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/theerudito/bytereport-go/native"
)

var (
	loadOnce sync.Once
	loadErr  error
)

// load writes the embedded native library to the user cache, opens it and binds its
// functions. It runs once; later calls return the same result.
func load() error {
	loadOnce.Do(func() {
		handle, err := openEmbedded()
		if err != nil {
			loadErr = err
			return
		}
		versionSymbol, err := lookupSymbol(handle, "bytereport_abi_version")
		if err != nil {
			loadErr = fmt.Errorf("native ByteReport library does not match this module: %w", err)
			return
		}
		symAbiVersion = versionSymbol
		if version := abiVersion(); version != 5 {
			loadErr = fmt.Errorf("native ByteReport ABI version %d is incompatible with version 5", version)
			return
		}
		loadErr = bindSymbols(handle)
	})
	return loadErr
}

func openEmbedded() (uintptr, error) {
	name, data := native.Library()
	if len(data) == 0 {
		return 0, errors.New("native ByteReport library is not included for this platform")
	}
	sum := sha256.Sum256(data)
	// The directory is named after the content hash, so a new version never reuses an old file.
	path := filepath.Join(cacheDir(), hex.EncodeToString(sum[:8]), name)
	if err := ensureFile(path, data, sum); err != nil {
		return 0, err
	}
	return openLibrary(path)
}

func cacheDir() string {
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "bytereport-go")
}

// ensureFile makes path hold exactly data. It writes to a temporary file and renames it, so
// a crash never leaves a partial library behind.
func ensureFile(path string, data []byte, sum [32]byte) error {
	if existing, err := os.ReadFile(path); err == nil && sha256.Sum256(existing) == sum {
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create native library directory: %w", err)
	}
	temp, err := os.CreateTemp(dir, "bytereport-*.tmp")
	if err != nil {
		return fmt.Errorf("create native library file: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return fmt.Errorf("write native library: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("write native library: %w", err)
	}
	if err := os.Chmod(tempName, 0o755); err != nil {
		return fmt.Errorf("prepare native library: %w", err)
	}
	if err := os.Rename(tempName, path); err != nil {
		return fmt.Errorf("install native library: %w", err)
	}
	return nil
}
