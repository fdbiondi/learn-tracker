package importer

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fdbiondi/learning-tracker/internal/core"
)

func TestCheck(t *testing.T) {
	for raw, want := range map[string][2]string{
		"https://master.dev/courses/demo/intro/":                    {"demo", "demo"},
		"https://www.youtube.com/watch?v=vid0000001a&list=PLx00001": {"", "playlist de YouTube"},
		"https://youtu.be/vid0000001a":                              {"", "video de YouTube"},
	} {
		slug, label, err := Check(raw)
		if err != nil || slug != want[0] || label != want[1] {
			t.Errorf("Check(%q) = %q, %q, %v", raw, slug, label, err)
		}
	}
	for _, raw := range []string{"https://example.com/x", "https://www.youtube.com/@canal"} {
		if _, _, err := Check(raw); err == nil || !strings.Contains(err.Error(), "URL no soportada") {
			t.Errorf("Check(%q): %v", raw, err)
		}
	}
}

func TestPrepare(t *testing.T) {
	dir := t.TempDir()
	calls := 0
	fetch := func(u string) (*core.Imported, error) {
		calls++
		return &core.Imported{Course: core.CourseInfo{Slug: "go-en-youtube", Source: "youtube", URL: u, Title: "Go",
			Chapters: []core.ChapterInfo{{Title: "Go", Dur: 60, Lessons: []core.LessonInfo{{Title: "A", URL: u, Dur: 60}}}}}}, nil
	}
	n, _, err := Prepare(dir, "https://youtu.be/vid0000001a", "", "2026-12-13", fetch)
	if err != nil || n.Path != filepath.Join(dir, "go-en-youtube.md") {
		t.Fatalf("Prepare: %v %v", n, err)
	}
	if _, err := os.Stat(n.Path); err == nil {
		t.Error("Prepare must not write")
	}
	n, _, err = Prepare(dir, "https://youtu.be/vid0000001a", "mi-slug", "2026-12-13", fetch)
	if err != nil || n.Slug() != "mi-slug" {
		t.Fatalf("--slug: %v %v", n, err)
	}
	if err := core.Write(n); err != nil {
		t.Fatal(err)
	}
	calls = 0
	if _, _, err := Prepare(dir, "https://youtu.be/vid0000001a", "mi-slug", "2026-12-13", fetch); err == nil || calls != 0 {
		t.Errorf("existing slug must fail before fetching: %v, %d calls", err, calls)
	}
	os.WriteFile(filepath.Join(dir, "demo.md"), []byte("x"), 0o644)
	if _, _, err := Prepare(dir, "https://master.dev/courses/demo/", "", "2026-12-13", fetch); err == nil || calls != 0 {
		t.Errorf("existing master.dev slug must fail before fetching: %v", err)
	}
	if _, _, err := Prepare(dir, "https://youtu.be/vid0000001a", "Mal", "2026-12-13", fetch); err == nil {
		t.Error("invalid slug")
	}
	if _, _, err := Prepare(filepath.Join(dir, "nope"), "https://youtu.be/vid0000001a", "", "2026-12-13", fetch); err == nil {
		t.Error("missing dir")
	}
	boom := func(string) (*core.Imported, error) { return nil, errors.New("boom") }
	if _, _, err := Prepare(dir, "https://youtu.be/vid0000001a", "", "2026-12-13", boom); err == nil {
		t.Error("fetch error")
	}
}
