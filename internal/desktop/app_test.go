package desktop

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fdbiondi/learning-tracker/internal/core"
	"github.com/fdbiondi/learning-tracker/internal/importer"
)

type fixture struct {
	a      *App
	dir    string
	opened []string
}

// setup copies the core fixtures (basic = in-progress, loose = wishlist,
// landing = catalog) into a temp vault.
func setup(t *testing.T) *fixture {
	t.Helper()
	vault := t.TempDir()
	dir := filepath.Join(vault, "Cursos")
	os.MkdirAll(dir, 0o755)
	for _, f := range []string{"basic.md", "loose.md", "landing.md"} {
		b, err := os.ReadFile(filepath.Join("..", "core", "testdata", f))
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, f), b, 0o644)
	}
	f := &fixture{dir: dir}
	f.a = New(Options{
		Store:     core.Store{Dir: dir},
		VaultPath: vault,
		Now:       func() time.Time { return time.Date(2026, 1, 8, 21, 40, 0, 0, time.UTC) },
		Open:      func(u string) error { f.opened = append(f.opened, u); return nil },
		Fetch: func(u string, _ importer.Progress) (*core.Imported, error) {
			if _, ok := core.ParseYouTube(u); ok {
				return &core.Imported{Warning: "se omitieron 1 videos privados o borrados", Course: core.CourseInfo{
					Slug: "go-en-youtube", Source: "youtube", URL: "https://www.youtube.com/playlist?list=PLtest0001", Title: "Go en YouTube",
					Chapters: []core.ChapterInfo{{Title: "Go en YouTube", Dur: 300, Lessons: []core.LessonInfo{{Title: "Uno", URL: "https://www.youtube.com/watch?v=vid0000001a", Dur: 300}}}},
				}}, nil
			}
			return &core.Imported{Course: core.CourseInfo{
				Slug: "new", Source: "master.dev", URL: "https://master.dev/courses/new/", Title: "New Course",
				Chapters: []core.ChapterInfo{{Title: "Only", Dur: 600, Lessons: []core.LessonInfo{{Title: "One", URL: "https://master.dev/courses/new/one/", Dur: 600}}}},
			}}, nil
		},
	})
	return f
}

func (f *fixture) read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func eq[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestState(t *testing.T) {
	f := setup(t)
	v := f.a.State()
	eq(t, "today", v.Today, "jue 08 ene")
	eq(t, "pace", v.Pace, "3m") // L2 10:00 + L3 3:00 in 4 weeks
	var counts []string
	for _, tab := range v.Tabs {
		counts = append(counts, tab.Label+":"+tab.Count)
	}
	eq(t, "tabs", strings.Join(counts, " "), "Inicio: En curso:1 Mis deseos:1 Catálogo:1 Terminados:0 Abandonados:0")

	var rows []string
	for _, r := range v.Rows {
		rows = append(rows, r.Title+"="+strings.Join(r.Slugs, ","))
	}
	eq(t, "rows", strings.Join(rows, " | "), "En curso=basic | Mis deseos=loose | Catálogo · Sin tema=landing")
	eq(t, "en curso note", v.Rows[0].Note, "1 · faltan 32m en total")
	eq(t, "list done", len(v.Lists["done"].Slugs), 0)

	b := v.Courses["basic"]
	eq(t, "basic.A", b.A, "L3 Basics · 36%")
	eq(t, "basic.B", b.B, "faltan 32m")
	eq(t, "basic.Current", b.Current, 3)
	// The fixture is idle for exactly 3 days on the test clock: "quieto".
	if !strings.HasPrefix(b.Detail, "quieto hace 3 días · d a Mis deseos · b a Abandonados · Ada Lovelace · lección 7:00 · capítulo 7:00 · curso 32m · llega ") {
		t.Errorf("basic.Detail = %q", b.Detail)
	}
	eq(t, "board.Meta", b.Board.Meta, "Ada Lovelace · 2 capítulos · 5 lecciones · 50m")
	eq(t, "board.Now", b.Board.Now, "L3 Basics · desde 3:00")
	eq(t, "board.Stamp", b.Board.Stamp, "05 ene")
	eq(t, "board.Status", b.Board.Status, "Último registro (05 ene): manual · L3 → 3:00")
	var left []string
	for _, r := range b.Board.Left {
		left = append(left, r.Label+"|"+r.Text+"|"+r.Value)
	}
	eq(t, "Lo que falta", strings.Join(left, " / "), "Lección|hasta el fin de L3 Basics|7:00 / Capítulo|Intro · 1 lección|7:00 / Curso|3 lecciones · 64% del tiempo|32m")
	if !b.Board.Left[0].Now || b.Board.Left[1].Now {
		t.Error("only the lesson row is 'now'")
	}
	eq(t, "chapters", len(b.Chapters), 2)
	eq(t, "ch1.Left", b.Chapters[0].Left, "7m")
	l3 := b.Chapters[0].Lessons[2]
	eq(t, "L3", l3.State+" "+l3.PosText+" "+l3.DurText, "started 3:00 10:00")
	eq(t, "L1 date", b.Chapters[0].Lessons[0].Date, "2026-01-02")

	// The wish leaves when basic arrives.
	w := v.Courses["loose"]
	arrival := strings.TrimPrefix(b.Detail[strings.Index(b.Detail, "llega ")+len("llega "):], "")
	day := arrival[strings.Index(arrival, " ")+1:] // without the weekday
	eq(t, "loose.B", w.B, "sale "+day)
	eq(t, "loose.Rank", w.Rank, 2)
	if !strings.HasPrefix(w.Detail, "deseo nº 2 · 30m · sale "+day+", llega ") {
		t.Errorf("loose.Detail = %q", w.Detail)
	}

	l := v.Courses["landing"]
	eq(t, "landing.A", l.A, "1h57")
	eq(t, "landing.Detail", l.Detail, "catálogo · 0 lecciones · 1h57 · d lo pasa a Mis deseos")
	eq(t, "landing.Board.Now", l.Board.Now, "sin lecciones")
	eq(t, "landing.chapters", len(l.Chapters), 3)
}

func (f *fixture) at(day int) {
	f.a.o.Now = func() time.Time { return time.Date(2026, 1, day, 21, 40, 0, 0, time.UTC) }
}

func TestStale(t *testing.T) {
	f := setup(t) // basic: last session 2026-01-05
	f.at(9)
	v := f.a.State()
	eq(t, "stale", v.Courses["basic"].Stale, "quieto hace 4 días")
	eq(t, "loose stale", v.Courses["loose"].Stale, "")
	if d := v.Courses["basic"].Detail; !strings.HasPrefix(d, "quieto hace 4 días · d a Mis deseos · b a Abandonados") {
		t.Errorf("detail = %q", d)
	}
	f.at(7)
	eq(t, "2 days idle", f.a.State().Courses["basic"].Stale, "")

	f.at(9)
	if r := f.a.Mark("basic", 4, "one", ""); !r.OK {
		t.Fatal(r)
	}
	eq(t, "after mark", f.a.State().Courses["basic"].Stale, "")
}

func TestStaleMoveOut(t *testing.T) {
	for status, want := range map[string]string{"dropped": "status: dropped", "wishlist": "status: wishlist"} {
		f := setup(t)
		f.at(9)
		if r := f.a.SetStatus("basic", status); !r.OK {
			t.Fatal(r)
		}
		eq(t, status, f.a.State().Courses["basic"].Stale, "")
		if got := f.read(t, "basic.md"); !strings.Contains(got, want) {
			t.Errorf("note lacks %q", want)
		}
	}
}

func TestTopicRows(t *testing.T) {
	note := func(slug, tags string) *core.Note {
		n, err := core.ParseNote([]byte("---\ntype: course\ntitle: " + slug + "\nstatus: catalog\ntags: " + tags + "\n---\n"))
		if err != nil {
			t.Fatal(err)
		}
		n.Path = "/x/" + slug + ".md"
		return n
	}
	rows := topicRows([]*core.Note{
		note("a", "[ai, openai]"), note("b", "[]"), note("c", "[ai]"), note("d", "[go, ai]"), note("e", "[db]"),
	})
	var got []string
	for _, r := range rows {
		got = append(got, r.Title+"="+strings.Join(r.Slugs, ","))
	}
	eq(t, "topics", strings.Join(got, " | "), "Catálogo · ai=a,c | Catálogo · db=e | Catálogo · go=d | Catálogo · Sin tema=b")
}

func TestMark(t *testing.T) {
	f := setup(t)
	r := f.a.Mark("basic", 4, "to", "")
	if !r.OK || r.Slug != "basic" {
		t.Fatalf("mark to: %+v", r)
	}
	got := f.read(t, "basic.md")
	for _, want := range []string{"- [x] 03 [Basics]", "- [x] 04 [Deep Dive](https://example.com/courses/basic/deep-dive/) · 20:00 ✅ 2026-01-08", "- 2026-01-08 · manual · L3–L4 ✅", "current_lesson: 5"} {
		if !strings.Contains(got, want) {
			t.Errorf("after 'to', note lacks %q:\n%s", want, got)
		}
	}
	if r := f.a.Mark("basic", 5, "at", "-2:00"); !r.OK {
		t.Fatalf("mark at: %+v", r)
	}
	if got := f.read(t, "basic.md"); !strings.Contains(got, "- [/] 05 Wrap up without link · 5:00 ⏸ 3:00") || !strings.Contains(got, "L3–L4 ✅ · L5 → 3:00") {
		t.Errorf("after 'at':\n%s", got)
	}
	if r := f.a.Mark("basic", 4, "undo", ""); !r.OK || r.Msg != "basic · L4 → pendiente" {
		t.Fatalf("undo: %+v", r)
	}
	if got := f.read(t, "basic.md"); !strings.Contains(got, "- [ ] 04 [Deep Dive]") {
		t.Errorf("after undo:\n%s", got)
	}
	if r := f.a.Mark("basic", 1, "one", ""); !r.OK || r.Msg != "basic · sin cambios" {
		t.Errorf("one on a watched lesson: %+v", r)
	}
	if r := f.a.Mark("basic", 9, "one", ""); r.OK {
		t.Errorf("missing lesson should fail: %+v", r)
	}
	if r := f.a.Mark("basic", 3, "at", " "); r.OK {
		t.Errorf("empty minute should fail: %+v", r)
	}
}

// Actions re-read the note: a change written meanwhile (e.g. by the
// extension) is kept.
func TestRereadBeforeWrite(t *testing.T) {
	f := setup(t)
	f.a.State()
	p := filepath.Join(f.dir, "basic.md")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(b), "## Sesiones\n", "## Sesiones\n- 2026-01-07 21:00–21:30 · ext · L1 ✅\n", 1)), 0o644)
	if r := f.a.Mark("basic", 4, "one", ""); !r.OK {
		t.Fatal(r)
	}
	got := f.read(t, "basic.md")
	if !strings.Contains(got, "2026-01-07 21:00–21:30 · ext · L1 ✅") || !strings.Contains(got, "- 2026-01-08 · manual · L4 ✅") {
		t.Errorf("lost the external change:\n%s", got)
	}
}

func TestStatusAndReorder(t *testing.T) {
	f := setup(t)
	if r := f.a.SetStatus("landing", "wishlist"); !r.OK || r.Msg != "landing · → Mis deseos" {
		t.Fatalf("to wishlist: %+v", r)
	}
	v := f.a.State()
	eq(t, "wishlist", strings.Join(v.Lists["wishlist"].Slugs, ","), "loose,landing")
	eq(t, "landing rank", v.Courses["landing"].Rank, 2)
	eq(t, "loose rank", v.Courses["loose"].Rank, 1)
	if r := f.a.Reorder("landing", -1); !r.OK || r.Msg != "landing · deseo 1" {
		t.Fatalf("K: %+v", r)
	}
	eq(t, "after K", strings.Join(f.a.State().Lists["wishlist"].Slugs, ","), "landing,loose")
	if r := f.a.Reorder("landing", -1); !r.OK || r.Msg != "landing · deseo 1" {
		t.Errorf("K at the top: %+v", r)
	}
	if r := f.a.Reorder("basic", 1); r.OK {
		t.Errorf("J outside the wishlist should fail: %+v", r)
	}
	if r := f.a.SetStatus("basic", "done"); !r.OK {
		t.Fatal(r)
	}
	v = f.a.State()
	c := v.Courses["basic"]
	eq(t, "done.A", c.A, "2 / 5 lecciones")
	eq(t, "done.B", c.B, "08 ene")
	eq(t, "done.Detail", c.Detail, "terminado el 08 ene · 50m")
	if got := f.read(t, "basic.md"); !strings.Contains(got, "finished: 2026-01-08") {
		t.Errorf("finished not set:\n%s", got)
	}
	if r := f.a.SetStatus("basic", "done"); r.Msg != "basic · ya está en Terminados" {
		t.Errorf("same status: %+v", r)
	}
	f.a.SetStatus("basic", "dropped")
	c = f.a.State().Courses["basic"]
	eq(t, "dropped", c.A+" | "+c.B+" | "+c.Detail, "2 / 5 lecciones | 36% | abandonado · L3 Basics · 36% visto · se puede retomar")
}

func TestRemove(t *testing.T) {
	f := setup(t)
	before := f.read(t, "landing.md")
	if r := f.a.CanRemove("landing"); !r.OK {
		t.Fatalf("CanRemove: %+v", r)
	}
	r := f.a.Remove("landing")
	if !r.OK || !strings.Contains(r.Msg, "papelera de Obsidian") {
		t.Fatalf("Remove: %+v", r)
	}
	if _, ok := f.a.State().Courses["landing"]; ok {
		t.Error("landing still in State")
	}
	b, err := os.ReadFile(filepath.Join(filepath.Dir(f.dir), ".trash", "landing.md"))
	if err != nil || string(b) != before {
		t.Errorf("trash: %v", err)
	}
	if r := f.a.Remove("landing"); r.OK {
		t.Error("removing twice should fail")
	}
}

func TestRemoveRefused(t *testing.T) {
	f := setup(t)
	f.a.SetStatus("basic", "catalog") // started, back in the Catálogo
	for slug, want := range map[string]string{"basic": "ya fue empezado", "loose": "no está en el Catálogo"} {
		for _, r := range []Result{f.a.CanRemove(slug), f.a.Remove(slug)} {
			if r.OK || !strings.Contains(r.Msg, want) {
				t.Errorf("%s: %+v, want %q", slug, r, want)
			}
		}
		if _, err := os.Stat(filepath.Join(f.dir, slug+".md")); err != nil {
			t.Errorf("%s moved", slug)
		}
	}
	if !strings.Contains(f.a.State().Lists["catalog"].Note, "D quita") {
		t.Error("Catálogo note does not mention D")
	}
}

func TestOpen(t *testing.T) {
	f := setup(t)
	f.a.Resume("basic", 0)
	f.a.Resume("basic", 4)
	f.a.Resume("loose", 0) // no URLs anywhere
	f.a.OpenObsidian("basic")
	eq(t, "opened", strings.Join(f.opened, " "), "https://example.com/courses/basic/basics/ https://example.com/courses/basic/deep-dive/ obsidian://open?vault="+filepath.Base(filepath.Dir(f.dir))+"&file=Cursos%2Fbasic")
	if r := f.a.Resume("loose", 0); r.OK || r.Msg != "error: loose no tiene URL" {
		t.Errorf("resume without URL: %+v", r)
	}
}

func TestAdd(t *testing.T) {
	f := setup(t)
	r := f.a.Add(" https://master.dev/courses/new/ ")
	if !r.OK || r.Slug != "new" || r.Msg != "importado new · 1 capítulos · 1 lecciones · 10m" {
		t.Fatalf("add: %+v", r)
	}
	if got := f.read(t, "new.md"); !strings.Contains(got, "status: catalog") || !strings.Contains(got, "added: 2026-01-08") {
		t.Errorf("new note:\n%s", got)
	}
	if r := f.a.Add("https://master.dev/courses/new/"); r.OK || r.Msg != "error: ya existe new.md" {
		t.Errorf("add twice: %+v", r)
	}
	if r := f.a.Add("https://example.com/x"); r.OK {
		t.Errorf("non master.dev URL: %+v", r)
	}
	r = f.a.Add("https://www.youtube.com/watch?v=vid0000001a&list=PLtest0001")
	if !r.OK || r.Slug != "go-en-youtube" || r.Msg != "importado go-en-youtube · 1 capítulos · 1 lecciones · 5m (se omitieron 1 videos privados o borrados)" {
		t.Fatalf("add youtube: %+v", r)
	}
	if got := f.read(t, "go-en-youtube.md"); !strings.Contains(got, "source: youtube\n") || !strings.Contains(got, "(https://www.youtube.com/watch?v=vid0000001a) · 5:00\n") {
		t.Errorf("youtube note:\n%s", got)
	}
	if r := f.a.Add("https://youtu.be/vid0000001a"); r.OK || r.Msg != "error: ya existe go-en-youtube.md" {
		t.Errorf("youtube twice: %+v", r)
	}
}

func TestAddStage(t *testing.T) {
	f := setup(t)
	eq(t, "idle", f.a.AddStage(), "")
	good := f.a.o.Fetch
	var during string
	f.a.o.Fetch = func(u string, p importer.Progress) (*core.Imported, error) {
		p(importer.StageLessons)
		during = f.a.AddStage()
		return good(u, p)
	}
	if r := f.a.Add("https://master.dev/courses/new/"); !r.OK {
		t.Fatalf("add: %+v", r)
	}
	eq(t, "during fetch", during, "leyendo lecciones")
	eq(t, "after add", f.a.AddStage(), "")
}

func TestFrontendEmbedded(t *testing.T) {
	for _, p := range []string{"frontend/index.html", "frontend/app.js", "frontend/style.css", "frontend/fonts/BarlowCondensed-700.woff2", "frontend/fonts/OFL.txt"} {
		if _, err := fs.Stat(Frontend, p); err != nil {
			t.Errorf("%s not embedded: %v", p, err)
		}
	}
}

func TestAddFailed(t *testing.T) {
	f := setup(t)
	log := importer.FailLog{Path: filepath.Join(t.TempDir(), "add-failed.log")}
	f.a.o.Failed = log
	good := f.a.o.Fetch
	f.a.o.Fetch = func(string, importer.Progress) (*core.Imported, error) { return nil, errors.New("sin red") }
	const u = "https://master.dev/courses/new/"
	if r := f.a.Add(u); r.OK || r.Msg != "error: sin red" {
		t.Errorf("failed add: %+v", r)
	}
	eq(t, "stage after failed add", f.a.AddStage(), "")
	if l, err := log.Pending(); err != nil || len(l) != 1 || l[0].URL != u {
		t.Errorf("pending: %v %v", l, err)
	}
	f.a.o.Fetch = good
	if r := f.a.Add(u); !r.OK {
		t.Errorf("add: %+v", r)
	}
	if l, _ := log.Pending(); len(l) != 0 {
		t.Errorf("after import: %v", l)
	}
}
