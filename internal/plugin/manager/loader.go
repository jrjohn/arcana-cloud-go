package manager

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"plugin"
	"regexp"

	pluginapi "github.com/jrjohn/arcana-cloud-go/internal/plugin/api"
)

// pluginSymbol is the exported variable every plugin provides.
const pluginSymbol = "ArcanaPlugin"

var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// verifiedCopy copies the file into a private directory while hashing it and
// returns the copy only when its digest is allowed. Loading the copy means the
// bytes that run are the bytes that were checked, even if the original is
// replaced in between.
func (m *Manager) verifiedCopy(path string) (copyPath string, cleanup func(), err error) {
	src, err := os.Open(path)
	if err != nil {
		return "", nil, fmt.Errorf("cannot read plugin: %w", err)
	}
	defer func() { _ = src.Close() }()

	dir, err := os.MkdirTemp("", "arcana-plugin-") // mode 0700
	if err != nil {
		return "", nil, fmt.Errorf("cannot create private plugin directory: %w", err)
	}
	remove := func() { _ = os.RemoveAll(dir) }
	defer func() {
		if err != nil {
			remove()
		}
	}()

	copyPath = filepath.Join(dir, filepath.Base(path))
	digest, err := copyAndHash(copyPath, src)
	if err != nil {
		return "", nil, fmt.Errorf("cannot copy plugin: %w", err)
	}
	if _, ok := m.allowed[digest]; !ok {
		return "", nil, fmt.Errorf("sha256 %s is not listed in plugin.allowed_sha256", digest)
	}
	return copyPath, remove, nil
}

func copyAndHash(dst string, src io.Reader) (string, error) {
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o500)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(out, hash), src)
	if err := errors.Join(copyErr, out.Close()); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// openNative opens a shared object built with `go build -buildmode=plugin`.
func openNative(path string) (pluginapi.Plugin, error) {
	lib, err := plugin.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w (server and plugin need CGO_ENABLED=1 and the same Go version, build flags and module versions)", err)
	}
	sym, err := lib.Lookup(pluginSymbol)
	if err != nil {
		return nil, err
	}
	switch p := sym.(type) {
	case pluginapi.Plugin: // var ArcanaPlugin myPlugin
		return p, nil
	case *pluginapi.Plugin: // var ArcanaPlugin api.Plugin = ...
		if *p != nil {
			return *p, nil
		}
	}
	return nil, fmt.Errorf("%s does not implement the Plugin interface", pluginSymbol)
}
