package assets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func vault(t *testing.T) string {
	t.Helper()
	v := t.TempDir()
	os.MkdirAll(filepath.Join(v, ".obsidian"), 0o755)
	return v
}

func results(a []Action) string {
	var s []string
	for _, x := range a {
		s = append(s, filepath.Base(x.Path)+"="+x.Result)
	}
	return strings.Join(s, " ")
}

func TestInitFresh(t *testing.T) {
	v := vault(t)
	a, err := Init(v, "Cursos", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := results(a); got != "course.md=creado Courses.base=creado templates.json=creado" {
		t.Errorf("first: %s", got)
	}
	b, _ := os.ReadFile(filepath.Join(v, ".obsidian", "templates.json"))
	if string(b) != "{\n  \"folder\": \"Cursos/_templates\"\n}\n" {
		t.Errorf("templates.json = %s", b)
	}
	a, _ = Init(v, "Cursos", false, false)
	if got := results(a); got != "course.md=sin cambios Courses.base=sin cambios templates.json=sin cambios" {
		t.Errorf("second: %s", got)
	}
}

func TestInitExisting(t *testing.T) {
	v := vault(t)
	os.MkdirAll(filepath.Join(v, "Cursos"), 0o755)
	os.WriteFile(filepath.Join(v, "Cursos", "Courses.base"), []byte("mine"), 0o644)
	os.WriteFile(filepath.Join(v, ".obsidian", "templates.json"), []byte(`{"folder":"Templates","dateFormat":"YYYY"}`), 0o644)

	a, err := Init(v, "Cursos", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := results(a); !strings.Contains(got, "Courses.base=existe distinto") || !strings.Contains(got, "templates.json=aviso") {
		t.Errorf("no force: %s", got)
	}
	if b, _ := os.ReadFile(filepath.Join(v, "Cursos", "Courses.base")); string(b) != "mine" {
		t.Error("Courses.base was touched")
	}

	a, _ = Init(v, "Cursos", true, true)
	if got := results(a); got != "course.md=sin cambios Courses.base=reescrito (dry-run) templates.json=reescrito (dry-run)" {
		t.Errorf("dry-run: %s", got)
	}
	a, _ = Init(v, "Cursos", true, false)
	b, _ := os.ReadFile(filepath.Join(v, ".obsidian", "templates.json"))
	if !strings.Contains(string(b), `"folder": "Cursos/_templates"`) || !strings.Contains(string(b), `"dateFormat": "YYYY"`) {
		t.Errorf("force: %s / %s", results(a), b)
	}
}

func TestInitNotAVault(t *testing.T) {
	if _, err := Init(t.TempDir(), "Cursos", false, false); err == nil {
		t.Error("should fail without .obsidian")
	}
}
