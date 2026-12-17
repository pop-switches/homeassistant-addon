package ota

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/pop-switches/homeassistant-addon/smart-switches/firmware"
)

// ExtractBundle reads a firmware-vX.Y.Z.tar and returns the content of every
// file the manifest lists, keyed by its path relative to app/. Each file's
// size and sha256 must match the manifest.
func ExtractBundle(bundle []byte, m *firmware.Manifest) (map[string][]byte, error) {
	want := make(map[string]firmware.ManifestFile, len(m.Files))
	for _, f := range m.Files {
		want[f.Path] = f
	}

	files := make(map[string][]byte, len(m.Files))
	tr := tar.NewReader(bytes.NewReader(bundle))

	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("read bundle: %w", err)
		}

		if hdr.Typeflag != tar.TypeReg {
			continue
		}

		path, ok := strings.CutPrefix(hdr.Name, "app/")
		if !ok {
			continue
		}

		entry, listed := want[path]
		if !listed {
			continue
		}

		if hdr.Size != entry.Size {
			return nil, fmt.Errorf("%s: size %d does not match manifest %d", path, hdr.Size, entry.Size)
		}

		data, err := io.ReadAll(io.LimitReader(tr, entry.Size))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}

		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != strings.ToLower(entry.SHA256) {
			return nil, fmt.Errorf("%s: sha256 does not match manifest", path)
		}

		files[path] = data
	}

	for path := range want {
		if _, ok := files[path]; !ok {
			return nil, fmt.Errorf("%s is in the manifest but not in the bundle", path)
		}
	}

	return files, nil
}
