package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const removeBase = `---
type: course
title: Demo
status: catalog
%s---

## 1 · Intro · 10:00

- [%s] 01 Hello · 5:00
- [ ] 02 World · 5:00

## Sesiones
%s`

func removeNote(t *testing.T, status, extraFront, state, sessions string) (*Note, Store, string) {
	t.Helper()
	vault := t.TempDir()
	dir := filepath.Join(vault, "Courses")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(removeBase, "status: catalog", "status: "+status, 1)
	path := filepath.Join(dir, "demo.md")
	if err := os.WriteFile(path, []byte(sprintf(text, extraFront, state, sessions)), 0o644); err != nil {
		t.Fatal(err)
	}
	n, err := ReadNote(path)
	if err != nil {
		t.Fatal(err)
	}
	return n, Store{Dir: dir}, vault
}

func sprintf(f string, a ...any) string {
	for _, v := range a {
		f = strings.Replace(f, "%s", v.(string), 1)
	}
	return f
}

func TestCanRemove(t *testing.T) {
	cases := []struct {
		name, status, front, state, sessions, want string
	}{
		{"clean", "catalog", "", " ", "", ""},
		{"started", "catalog", "started: 2026-01-01\n", " ", "", "tiene fecha de inicio"},
		{"watched", "catalog", "", "x", "", "tiene lecciones vistas"},
		{"in progress lesson", "catalog", "", "/", "", "tiene lecciones vistas"},
		{"sessions", "catalog", "", " ", "- 2026-01-02 · manual · L1 ✅\n", "tiene sesiones registradas"},
		{"wishlist", "wishlist", "", " ", "", "no está en el Catálogo (está en Mis deseos)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n, _, _ := removeNote(t, c.status, c.front, c.state, c.sessions)
			err := CanRemove(n)
			if c.want == "" {
				if err != nil || n.EverStarted() {
					t.Fatalf("want removable, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "«Demo»") {
				t.Fatalf("want %q, got %v", c.want, err)
			}
			if c.status == "catalog" && !strings.Contains(err.Error(), "ya fue empezado") {
				t.Errorf("message should say already started: %v", err)
			}
		})
	}
}

func TestRemove(t *testing.T) {
	n, store, vault := removeNote(t, "catalog", "", " ", "")
	orig, _ := os.ReadFile(n.Path)
	dest, err := Remove(n, TrashPath(vault))
	if err != nil {
		t.Fatal(err)
	}
	if dest != filepath.Join(vault, ".trash", "demo.md") {
		t.Errorf("dest = %s", dest)
	}
	got, _ := os.ReadFile(dest)
	if string(got) != string(orig) {
		t.Error("trash content differs")
	}
	if _, err := os.Stat(n.Path); !os.IsNotExist(err) {
		t.Error("original still there")
	}
	if notes, _ := store.List(); len(notes) != 0 {
		t.Errorf("List returned %d notes", len(notes))
	}
}

func TestRemoveNameClash(t *testing.T) {
	n, _, vault := removeNote(t, "catalog", "", " ", "")
	orig, _ := os.ReadFile(n.Path)
	trash := TrashPath(vault)
	os.MkdirAll(trash, 0o755)
	os.WriteFile(filepath.Join(trash, "demo.md"), []byte("other"), 0o644)
	dest, err := Remove(n, trash)
	if err != nil {
		t.Fatal(err)
	}
	if dest != filepath.Join(trash, "demo 1.md") {
		t.Errorf("dest = %s", dest)
	}
	if b, _ := os.ReadFile(filepath.Join(trash, "demo.md")); string(b) != "other" {
		t.Error("existing trash note was changed")
	}
	if b, _ := os.ReadFile(dest); string(b) != string(orig) {
		t.Error("moved note differs")
	}
}

func TestRemoveRefusedMovesNothing(t *testing.T) {
	n, _, vault := removeNote(t, "catalog", "started: 2026-01-01\n", " ", "")
	if _, err := Remove(n, TrashPath(vault)); err == nil {
		t.Fatal("want error")
	}
	if _, err := os.Stat(n.Path); err != nil {
		t.Error("note moved")
	}
	if _, err := os.Stat(TrashPath(vault)); !os.IsNotExist(err) {
		t.Error("trash created for a refused removal")
	}
}
