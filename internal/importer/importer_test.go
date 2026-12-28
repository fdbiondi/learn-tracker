package importer

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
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
	fetch := func(u string, _ Progress) (*core.Imported, error) {
		calls++
		return &core.Imported{Course: core.CourseInfo{Slug: "go-en-youtube", Source: "youtube", URL: u, Title: "Go",
			Chapters: []core.ChapterInfo{{Title: "Go", Dur: 60, Lessons: []core.LessonInfo{{Title: "A", URL: u, Dur: 60}}}}}}, nil
	}
	n, _, err := Prepare(dir, "https://youtu.be/vid0000001a", "", "2026-12-13", fetch, nil)
	if err != nil || n.Path != filepath.Join(dir, "go-en-youtube.md") {
		t.Fatalf("Prepare: %v %v", n, err)
	}
	if _, err := os.Stat(n.Path); err == nil {
		t.Error("Prepare must not write")
	}
	n, _, err = Prepare(dir, "https://youtu.be/vid0000001a", "mi-slug", "2026-12-13", fetch, nil)
	if err != nil || n.Slug() != "mi-slug" {
		t.Fatalf("--slug: %v %v", n, err)
	}
	if err := core.Write(n); err != nil {
		t.Fatal(err)
	}
	calls = 0
	if _, _, err := Prepare(dir, "https://youtu.be/vid0000001a", "mi-slug", "2026-12-13", fetch, nil); err == nil || calls != 0 {
		t.Errorf("existing slug must fail before fetching: %v, %d calls", err, calls)
	}
	os.WriteFile(filepath.Join(dir, "demo.md"), []byte("x"), 0o644)
	if _, _, err := Prepare(dir, "https://master.dev/courses/demo/", "", "2026-12-13", fetch, nil); err == nil || calls != 0 {
		t.Errorf("existing master.dev slug must fail before fetching: %v", err)
	}
	if _, _, err := Prepare(dir, "https://youtu.be/vid0000001a", "Mal", "2026-12-13", fetch, nil); err == nil {
		t.Error("invalid slug")
	}
	if _, _, err := Prepare(filepath.Join(dir, "nope"), "https://youtu.be/vid0000001a", "", "2026-12-13", fetch, nil); err == nil {
		t.Error("missing dir")
	}
	boom := func(string, Progress) (*core.Imported, error) { return nil, errors.New("boom") }
	if _, _, err := Prepare(dir, "https://youtu.be/vid0000001a", "", "2026-12-13", boom, nil); err == nil {
		t.Error("fetch error")
	}
}

func TestStageString(t *testing.T) {
	for s, want := range map[Stage]string{
		StageSource: "consultando la fuente", StageLessons: "leyendo lecciones", StageSaving: "guardando", 0: "",
	} {
		if s.String() != want {
			t.Errorf("Stage(%d) = %q, want %q", s, s.String(), want)
		}
	}
}

func TestProgress(t *testing.T) {
	dir := t.TempDir()
	fetch := func(u string, p Progress) (*core.Imported, error) {
		p.report(StageLessons)
		return &core.Imported{Course: core.CourseInfo{Slug: "go", Source: "youtube", URL: u, Title: "Go",
			Chapters: []core.ChapterInfo{{Title: "Go", Dur: 60, Lessons: []core.LessonInfo{{Title: "A", URL: u, Dur: 60}}}}}}, nil
	}
	var got []Stage
	p := func(s Stage) { got = append(got, s) }
	n, _, err := Prepare(dir, "https://youtu.be/vid0000001a", "", "2026-12-13", fetch, p)
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(n, p); err != nil {
		t.Fatal(err)
	}
	if want := []Stage{StageSource, StageLessons, StageSaving}; !slices.Equal(got, want) {
		t.Errorf("stages = %v, want %v", got, want)
	}

	// Validation errors report nothing (slug now exists, invalid slug).
	got = nil
	if _, _, err := Prepare(dir, "https://youtu.be/vid0000001a", "go", "2026-12-13", fetch, p); !errors.Is(err, ErrExists) {
		t.Errorf("existing: %v", err)
	}
	if _, _, err := Prepare(dir, "https://youtu.be/vid0000001a", "Mal", "2026-12-13", fetch, p); err == nil {
		t.Error("invalid slug")
	}
	if len(got) != 0 {
		t.Errorf("validation errors reported %v", got)
	}

	// nil Progress is fine.
	n.Path = filepath.Join(dir, "otro.md")
	if _, _, err := Prepare(dir, "https://youtu.be/vid0000001a", "otro", "2026-12-13", fetch, nil); err != nil {
		t.Error(err)
	}
	if err := Save(n, nil); err != nil {
		t.Error(err)
	}
}
