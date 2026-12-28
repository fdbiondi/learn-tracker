package nativehost

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Manifest is the Native Messaging host manifest Chrome reads.
type Manifest struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Path           string   `json:"path"`
	Type           string   `json:"type"`
	AllowedOrigins []string `json:"allowed_origins"`
}

// ManifestDir is Google Chrome's per-user host directory on Linux.
func ManifestDir() (string, error) {
	cfg := os.Getenv("XDG_CONFIG_HOME")
	if cfg == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		cfg = filepath.Join(home, ".config")
	}
	return filepath.Join(cfg, "google-chrome", "NativeMessagingHosts"), nil
}

// ManifestBytes renders the manifest for the binary at exe.
func ManifestBytes(exe string) ([]byte, error) {
	m := Manifest{
		Name:           Name,
		Description:    "Learning Tracker: escribe el progreso de cursos en el vault",
		Path:           exe,
		Type:           "stdio",
		AllowedOrigins: []string{"chrome-extension://" + ExtensionID + "/"},
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Install writes <dir>/<Name>.json pointing to exe. An existing different
// manifest is left alone unless force. It returns the path and what happened.
func Install(dir, exe string, force, dry bool) (path, result string, err error) {
	if !filepath.IsAbs(exe) {
		return "", "", fmt.Errorf("la ruta del binario debe ser absoluta: %s", exe)
	}
	if strings.Contains(exe, string(filepath.Separator)+"go-build") {
		return "", "", fmt.Errorf("%s es un binario temporal de `go run`; usá el instalado (`go install ./cmd/learn`)", exe)
	}
	want, err := ManifestBytes(exe)
	if err != nil {
		return "", "", err
	}
	path = filepath.Join(dir, Name+".json")
	cur, err := os.ReadFile(path)
	switch {
	case err == nil && bytes.Equal(cur, want):
		return path, "ya está instalado", nil
	case err == nil && !force:
		return path, "existe y difiere: no se tocó (usar --force)", nil
	case err != nil && !os.IsNotExist(err):
		return "", "", err
	}
	verb := "escrito"
	if err == nil {
		verb = "reescrito"
	}
	if dry {
		return path, "dry-run: sería " + verb, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(path, want, 0o644); err != nil {
		return "", "", err
	}
	return path, verb, nil
}
