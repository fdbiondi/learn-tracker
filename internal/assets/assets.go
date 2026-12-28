// Package assets embeds the note template and Courses.base (2c) and
// implements "learn init".
package assets

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed course.md
var CourseTemplate []byte

//go:embed Courses.base
var CoursesBase []byte

// TemplatesDir is the folder for Obsidian templates inside courses_dir.
const TemplatesDir = "_templates"

// Action is one result line of Init.
type Action struct {
	Path   string
	Result string // "creado", "reescrito", "sin cambios", "existe distinto (usar --force)", "aviso: ..."
}

// Init writes what is missing inside <vault>/<coursesDir>: _templates/course.md,
// Courses.base, and .obsidian/templates.json with folder = <coursesDir>/_templates.
// Existing files that differ are left untouched unless force. If
// templates.json points to another folder it is not changed (a warning is
// returned) unless force. With dryRun nothing is written.
func Init(vault, coursesDir string, force, dryRun bool) ([]Action, error) {
	obsidian := filepath.Join(vault, ".obsidian")
	if fi, err := os.Stat(obsidian); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("%s no parece un vault de Obsidian (falta .obsidian/)", vault)
	}
	courses := filepath.Join(vault, coursesDir)
	var actions []Action
	for _, f := range []struct {
		path string
		data []byte
	}{
		{filepath.Join(courses, TemplatesDir, "course.md"), CourseTemplate},
		{filepath.Join(courses, "Courses.base"), CoursesBase},
	} {
		a, err := writeFile(f.path, f.data, force, dryRun)
		if err != nil {
			return actions, err
		}
		actions = append(actions, a)
	}
	a, err := templatesJSON(filepath.Join(obsidian, "templates.json"), filepath.ToSlash(filepath.Join(coursesDir, TemplatesDir)), force, dryRun)
	if err != nil {
		return actions, err
	}
	return append(actions, a), nil
}

func writeFile(path string, data []byte, force, dryRun bool) (Action, error) {
	cur, err := os.ReadFile(path)
	switch {
	case err == nil && bytes.Equal(cur, data):
		return Action{path, "sin cambios"}, nil
	case err == nil && !force:
		return Action{path, "existe distinto (no se toca; usar --force)"}, nil
	case err != nil && !os.IsNotExist(err):
		return Action{}, err
	}
	result := "creado"
	if err == nil {
		result = "reescrito"
	}
	if dryRun {
		return Action{path, result + " (dry-run)"}, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return Action{}, err
	}
	return Action{path, result}, os.WriteFile(path, data, 0o644)
}

// templatesJSON sets "folder" keeping every other key of the file.
func templatesJSON(path, folder string, force, dryRun bool) (Action, error) {
	m := map[string]any{}
	b, err := os.ReadFile(path)
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		return Action{}, err
	}
	if exists {
		if err := json.Unmarshal(b, &m); err != nil {
			return Action{}, fmt.Errorf("%s: %w", path, err)
		}
	}
	cur, _ := m["folder"].(string)
	switch {
	case cur == folder:
		return Action{path, "sin cambios"}, nil
	case cur != "" && !force:
		return Action{path, fmt.Sprintf("aviso: la carpeta de plantillas es %q; no se cambia (usar --force para apuntarla a %q)", cur, folder)}, nil
	}
	m["folder"] = folder
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return Action{}, err
	}
	result := "creado"
	if exists {
		result = "reescrito"
	}
	if dryRun {
		return Action{path, result + " (dry-run)"}, nil
	}
	return Action{path, result}, os.WriteFile(path, append(out, '\n'), 0o644)
}
