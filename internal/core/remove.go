package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var statusLabels = map[string]string{
	"in-progress": "En curso", "wishlist": "Mis deseos", "catalog": "Catálogo", "done": "Terminados", "dropped": "Abandonados",
}

// StatusLabel returns the display label of a status (the status itself if unknown).
func StatusLabel(status string) string {
	if l, ok := statusLabels[status]; ok {
		return l
	}
	return status
}

// startedReason returns why the course counts as ever started ("" if it never was).
func (n *Note) startedReason() string {
	if n.Front.Get("started") != "" {
		return "tiene fecha de inicio"
	}
	for _, l := range n.Lessons() {
		if l.State != Pending {
			return "tiene lecciones vistas"
		}
	}
	if n.LastSessionDate() != "" {
		return "tiene sesiones registradas"
	}
	return ""
}

// EverStarted reports whether the course was ever started: it has a start
// date, a watched or started lesson, or recorded sessions.
func (n *Note) EverStarted() bool { return n.startedReason() != "" }

// CanRemove returns nil if the course can be removed (it is in the Catálogo
// and was never started), or an error that explains why not.
func CanRemove(n *Note) error {
	if st := n.Status(); st != "catalog" {
		return fmt.Errorf("«%s» no está en el Catálogo (está en %s): solo se pueden quitar cursos del Catálogo", n.Title(), StatusLabel(st))
	}
	if r := n.startedReason(); r != "" {
		return fmt.Errorf("«%s» ya fue empezado (%s): solo se pueden quitar cursos que nunca se empezaron", n.Title(), r)
	}
	return nil
}

// TrashPath is Obsidian's trash folder inside the vault.
func TrashPath(vaultPath string) string { return filepath.Join(vaultPath, ".trash") }

// Remove moves the note to trashDir, byte for byte, never overwriting a note
// already there (a numeric suffix is added, as Obsidian does). It returns the
// destination path.
func Remove(n *Note, trashDir string) (string, error) {
	if err := CanRemove(n); err != nil {
		return "", err
	}
	if err := os.MkdirAll(trashDir, 0o755); err != nil {
		return "", err
	}
	slug := n.Slug()
	for i := 0; ; i++ {
		name := slug + ".md"
		if i > 0 {
			name = fmt.Sprintf("%s %d.md", slug, i)
		}
		dest := filepath.Join(trashDir, name)
		// Link fails if dest exists, so nothing is ever overwritten.
		err := os.Link(n.Path, dest)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if err := os.Remove(n.Path); err != nil {
			os.Remove(dest)
			return "", err
		}
		return dest, nil
	}
}
