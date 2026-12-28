// Package desktopentry writes the launcher entry of learn-desktop (F4):
// ~/.local/share/applications/learn-desktop.desktop and its icon in
// ~/.local/share/icons/hicolor/scalable/apps/. Only "learn desktop-entry
// install" calls it.
package desktopentry

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Name is the binary, the icon and the window class (linux.Options.ProgramName).
const Name = "learn-desktop"

//go:embed icon.svg
var Icon []byte

// DataDir is $XDG_DATA_HOME or ~/.local/share.
func DataDir() (string, error) {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share"), nil
}

// Entry renders the .desktop file for the binary at exe.
func Entry(exe string) []byte {
	return []byte(strings.Join([]string{
		"[Desktop Entry]",
		"Type=Application",
		"Name=Learning",
		"Comment=Learning Tracker: dónde quedé en cada curso",
		"Exec=" + exe,
		"Icon=" + Name,
		"Terminal=false",
		"Categories=Education;",
		"StartupWMClass=" + Name,
		"",
	}, "\n"))
}

// File is one file to install and what happened to it.
type File struct {
	Path   string
	Result string
}

// Install writes the entry (pointing to exe) and the icon under dataDir. An
// existing different file is left alone unless force.
func Install(dataDir, exe string, force, dry bool) ([]File, error) {
	if !filepath.IsAbs(exe) {
		return nil, fmt.Errorf("la ruta del binario debe ser absoluta: %s", exe)
	}
	if strings.Contains(exe, string(filepath.Separator)+"go-build") {
		return nil, fmt.Errorf("%s es un binario temporal de `go run`; usá el instalado", exe)
	}
	files := []struct {
		path string
		data []byte
	}{
		{filepath.Join(dataDir, "applications", Name+".desktop"), Entry(exe)},
		{filepath.Join(dataDir, "icons", "hicolor", "scalable", "apps", Name+".svg"), Icon},
	}
	var out []File
	for _, f := range files {
		res, err := write(f.path, f.data, force, dry)
		if err != nil {
			return out, err
		}
		out = append(out, File{Path: f.path, Result: res})
	}
	return out, nil
}

func write(path string, want []byte, force, dry bool) (string, error) {
	cur, err := os.ReadFile(path)
	switch {
	case err == nil && bytes.Equal(cur, want):
		return "ya está instalado", nil
	case err == nil && !force:
		return "existe y difiere: no se tocó (usar --force)", nil
	case err != nil && !os.IsNotExist(err):
		return "", err
	}
	verb := "escrito"
	if err == nil {
		verb = "reescrito"
	}
	if dry {
		return "dry-run: sería " + verb, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, want, 0o644); err != nil {
		return "", err
	}
	return verb, nil
}
