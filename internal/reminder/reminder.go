// Package reminder writes the systemd user units that run "learn stale
// --notify" every day at 9:00. Only "learn reminder install|uninstall" calls it.
package reminder

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Unit names (uninstall relies on them).
const (
	ServiceName = "learn-stale.service"
	TimerName   = "learn-stale.timer"
)

// UnitDir is $XDG_CONFIG_HOME/systemd/user or ~/.config/systemd/user.
func UnitDir() (string, error) {
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return filepath.Join(d, "systemd", "user"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "systemd", "user"), nil
}

// Service renders the oneshot unit for the binary at exe.
func Service(exe string) []byte {
	return []byte(strings.Join([]string{
		"[Unit]",
		"Description=Learning Tracker: aviso de cursos quietos",
		"",
		"[Service]",
		"Type=oneshot",
		"ExecStart=" + exe + " stale --notify",
		"",
	}, "\n"))
}

// Timer renders the daily 9:00 timer; Persistent fires it once on boot if the
// computer was off at 9:00.
func Timer() []byte {
	return []byte(strings.Join([]string{
		"[Unit]",
		"Description=Learning Tracker: aviso diario de cursos quietos",
		"",
		"[Timer]",
		"OnCalendar=*-*-* 09:00:00",
		"Persistent=true",
		"",
		"[Install]",
		"WantedBy=timers.target",
		"",
	}, "\n"))
}

// File is one file and what happened to it.
type File struct {
	Path   string
	Result string
}

// Install writes both units under dir. An existing different file is left
// alone unless force.
func Install(dir, exe string, force, dry bool) ([]File, error) {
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
		{filepath.Join(dir, ServiceName), Service(exe)},
		{filepath.Join(dir, TimerName), Timer()},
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

// Uninstall removes both units from dir.
func Uninstall(dir string, dry bool) ([]File, error) {
	var out []File
	for _, name := range []string{TimerName, ServiceName} {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err != nil {
			if os.IsNotExist(err) {
				out = append(out, File{Path: path, Result: "no estaba"})
				continue
			}
			return out, err
		}
		if dry {
			out = append(out, File{Path: path, Result: "dry-run: sería borrado"})
			continue
		}
		if err := os.Remove(path); err != nil {
			return out, err
		}
		out = append(out, File{Path: path, Result: "borrado"})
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
