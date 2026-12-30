package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"github.com/fdbiondi/learning-tracker/internal/core"
	"github.com/fdbiondi/learning-tracker/internal/importer"
)

var reANSI = regexp.MustCompile(`\x1b\[[0-9;]*m`)

type fixture struct {
	m      *Model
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
	f.m = New(Options{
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
	f.m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	return f
}

func (f *fixture) keys(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "tab":
			msg = tea.KeyMsg{Type: tea.KeyTab}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		_, cmd := f.m.Update(msg)
		// Run commands that write (import), not the cursor blink.
		if cmd != nil && f.m.busy {
			f.feed(cmd)
		}
	}
}

// feed runs cmd and gives its message to the model; a batch runs in order
// (the import first, then the stage reader and the spinner tick).
func (f *fixture) feed(cmd tea.Cmd) {
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			if c != nil {
				f.feed(c)
			}
		}
	case nil:
	default:
		f.m.Update(msg)
	}
}

func (f *fixture) view() string { return reANSI.ReplaceAllString(f.m.View(), "") }

func (f *fixture) read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestViewBoard(t *testing.T) {
	f := setup(t)
	v := f.view()
	if testing.Verbose() {
		fmt.Println(v)
	}
	for _, want := range []string{
		"learn", "1 En curso", "5 Abandonados", "jue 08 ene 21:40",
		"─ Salidas", "▶ Basic Course", "L3", "36%",
		"─ Próximos deseos", "1 Loose",
		"─ Sellos de la semana", "05 ene  Basic Course", "L3 → 3:00",
		"ritmo 4 sem:",
		"Próxima parada  L3 Basics · desde 3:00 (faltan 7:00)",
		"master.dev · Ada Lovelace", "18m de 50m · 2/5 lecciones",
		"✓ 01 Welcome", "● 03 Basics", "3:00 /", "· 04 Deep Dive",
		"m marcar hasta acá", "q salir",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("view lacks %q", want)
		}
	}
	for i, line := range strings.Split(v, "\n") {
		if w := len([]rune(line)); w > 120 {
			t.Errorf("line %d is %d wide", i, w)
		}
	}
}

func TestTabsAndSearch(t *testing.T) {
	f := setup(t)
	f.keys(t, "3")
	if v := f.view(); !strings.Contains(v, "─ Catálogo (1)") || !strings.Contains(v, "▶ Landing") || !strings.Contains(v, "sin lecciones") {
		t.Errorf("catalog tab:\n%s", v)
	}
	f.keys(t, "2", "/", "x", "y", "enter")
	if v := f.view(); !strings.Contains(v, "─ Mis deseos (0)") || !strings.Contains(v, "filtro: xy") {
		t.Errorf("filtered wishlist:\n%s", v)
	}
	f.keys(t, "esc")
	if v := f.view(); !strings.Contains(v, "▶  1 Loose") && !strings.Contains(v, "▶ 1 Loose") && !strings.Contains(v, "Loose") {
		t.Errorf("filter not cleared:\n%s", v)
	}
}

func TestMarkActions(t *testing.T) {
	f := setup(t)
	// The lesson cursor starts on the current lesson (L3); move to L4.
	f.keys(t, "tab", "down", "m")
	got := f.read(t, "basic.md")
	for _, want := range []string{
		"- [x] 03 [Basics](https://example.com/courses/basic/basics/) · 10:00 ✅ 2026-01-08",
		"- [x] 04 [Deep Dive](https://example.com/courses/basic/deep-dive/) · 20:00 ✅ 2026-01-08",
		"- 2026-01-08 · manual · L3–L4 ✅",
		"done_lessons: 4",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("after m: lacks %q\n%s", want, got)
		}
	}
	if !strings.Contains(f.view(), "basic · L3–L4 ✅") {
		t.Errorf("status:\n%s", f.view())
	}

	f.keys(t, "u")
	if got := f.read(t, "basic.md"); !strings.Contains(got, "- [ ] 04 [Deep Dive](https://example.com/courses/basic/deep-dive/) · 20:00\n") {
		t.Errorf("after u:\n%s", got)
	}

	f.keys(t, "p", "-", "5", ":", "0", "0", "enter")
	if got := f.read(t, "basic.md"); !strings.Contains(got, "· 20:00 ⏸ 15:00") || !strings.Contains(got, "L3–L4 ✅ · L4 → 15:00") {
		t.Errorf("after p:\n%s", got)
	}

	f.keys(t, "down", "x")
	if got := f.read(t, "basic.md"); !strings.Contains(got, "- [x] 05 Wrap up without link · 5:00 ✅ 2026-01-08") {
		t.Errorf("after x:\n%s", got)
	}

	f.keys(t, "p", "9", "9", ":", "0", "0", "enter")
	if v := f.view(); !strings.Contains(v, "error: la posición 99:00 es mayor") {
		t.Errorf("bad position:\n%s", v)
	}
}

func TestWriteRereadsDisk(t *testing.T) {
	f := setup(t)
	// Someone (the extension) writes the note while the TUI is open.
	path := filepath.Join(f.dir, "basic.md")
	b, _ := os.ReadFile(path)
	os.WriteFile(path, []byte(strings.Replace(string(b), "## Sesiones\n", "## Sesiones\n- 2026-01-08 21:00–21:10 · ext · L1 ✅\n", 1)), 0o644)
	f.keys(t, "tab", "down", "down", "x")
	got := f.read(t, "basic.md")
	if !strings.Contains(got, "21:00–21:10 · ext · L1 ✅") || !strings.Contains(got, "· manual · L5 ✅") {
		t.Errorf("lost the external change:\n%s", got)
	}
}

func TestStatusAndReorder(t *testing.T) {
	f := setup(t)
	f.keys(t, "3", "d") // landing → Mis deseos (last)
	if got := f.read(t, "landing.md"); !strings.Contains(got, "status: wishlist") || !strings.Contains(got, "priority: 2") {
		t.Errorf("after d:\n%s", got)
	}
	if got := f.read(t, "loose.md"); !strings.Contains(got, "priority: 1") {
		t.Errorf("loose renumbered:\n%s", got)
	}
	f.keys(t, "2", "down", "K") // Landing up to 1
	if got := f.read(t, "landing.md"); !strings.Contains(got, "priority: 1") {
		t.Errorf("after K:\n%s", got)
	}
	if !strings.Contains(f.view(), "▶  1 Landing") {
		t.Errorf("selection does not follow:\n%s", f.view())
	}
	f.keys(t, "s")
	if got := f.read(t, "landing.md"); !strings.Contains(got, "status: in-progress") || !strings.Contains(got, "started: 2026-01-08") || strings.Contains(got, "priority: 1") {
		t.Errorf("after s:\n%s", got)
	}
	f.keys(t, "1", "J")
	if v := f.view(); !strings.Contains(v, "error: J/K reordena Mis deseos") {
		t.Errorf("J outside wishlist:\n%s", v)
	}
}

func TestRemovePrompt(t *testing.T) {
	const keys = "s confirma · cualquier otra tecla cancela"
	long := strings.Repeat("Curso larguísimo ", 6)
	short := "¿Quitar «Landing»? va a la papelera de Obsidian · " + keys
	cases := []struct {
		name, title string
		w           int
		exact       string
		ellipsis    bool
		dest        bool
		keysShown   bool
	}{
		{"short", "Landing", 120, short, false, true, true},
		{"long wide", long, 120, "", true, true, true},
		{"long narrow", long, 70, "", true, false, true},
		{"tiny", long, 30, "", false, false, false},
	}
	for _, c := range cases {
		got := removePrompt(c.title, c.w)
		if w := runewidth.StringWidth(got); w > c.w {
			t.Errorf("%s: width %d > %d: %q", c.name, w, c.w, got)
		}
		if c.exact != "" && got != c.exact {
			t.Errorf("%s: got %q", c.name, got)
		}
		if strings.Contains(got, "…") != c.ellipsis && c.name != "tiny" {
			t.Errorf("%s: ellipsis mismatch: %q", c.name, got)
		}
		if strings.Contains(got, "papelera") != c.dest {
			t.Errorf("%s: destination mismatch: %q", c.name, got)
		}
		if c.keysShown && !strings.HasSuffix(got, keys) {
			t.Errorf("%s: keys missing: %q", c.name, got)
		}
	}
}

func TestRemoveLongTitleView(t *testing.T) {
	f := setup(t)
	f.m.Update(tea.WindowSizeMsg{Width: 70, Height: 36})
	f.m.prompt = promptRemove
	f.m.removeTitle = strings.Repeat("Curso larguísimo ", 6)
	v := f.view()
	if !strings.Contains(v, "s confirma · cualquier otra tecla cancela") {
		t.Errorf("keys not visible:\n%s", v)
	}
	for _, l := range strings.Split(v, "\n") {
		if lipgloss.Width(l) > 70 {
			t.Errorf("line wider than 70 (%d): %q", lipgloss.Width(l), l)
		}
	}
}

// at moves the TUI clock to a day in January 2026 and re-reads the notes.
func (f *fixture) at(day int) {
	f.m.o.Now = func() time.Time { return time.Date(2026, 1, day, 21, 40, 0, 0, time.UTC) }
	f.m.reload("")
}

func TestStaleMark(t *testing.T) {
	f := setup(t) // basic: last session 2026-01-05
	f.at(9)
	if v := f.view(); !strings.Contains(v, "quieto hace 4 días") {
		t.Errorf("no mark:\n%s", v)
	}
	f.at(7)
	if v := f.view(); strings.Contains(v, "quieto hace") {
		t.Errorf("mark with 2 idle days:\n%s", v)
	}
}

func TestStaleClearedBySession(t *testing.T) {
	f := setup(t)
	f.at(9)
	f.keys(t, "tab", "down", "m")
	if v := f.view(); strings.Contains(v, "quieto hace") {
		t.Errorf("mark after session:\n%s", v)
	}
}

func TestStaleMoveOut(t *testing.T) {
	for key, status := range map[string]string{"b": "status: dropped", "d": "status: wishlist"} {
		f := setup(t)
		f.at(9)
		f.keys(t, key)
		if got := f.read(t, "basic.md"); !strings.Contains(got, status) {
			t.Errorf("%s: note lacks %q", key, status)
		}
		if v := f.view(); strings.Contains(v, "quieto hace") {
			t.Errorf("%s: mark remains:\n%s", key, v)
		}
	}
}

func TestRemove(t *testing.T) {
	f := setup(t)
	f.keys(t, "3", "D")
	if v := f.view(); !strings.Contains(v, "¿Quitar «Landing»?") || !strings.Contains(v, "papelera de Obsidian") {
		t.Fatalf("no confirmation:\n%s", v)
	}
	before := f.read(t, "landing.md")
	for _, k := range []string{"n", "esc"} {
		f.keys(t, k)
		if v := f.view(); strings.Contains(v, "¿Quitar") || !strings.Contains(v, "cancelado") {
			t.Errorf("%s did not cancel:\n%s", k, v)
		}
		if f.read(t, "landing.md") != before {
			t.Fatal("note changed after cancel")
		}
		f.keys(t, "D")
	}
	f.keys(t, "s")
	if _, err := os.Stat(filepath.Join(f.dir, "landing.md")); !os.IsNotExist(err) {
		t.Error("landing still in the courses folder")
	}
	trashed, err := os.ReadFile(filepath.Join(filepath.Dir(f.dir), ".trash", "landing.md"))
	if err != nil || string(trashed) != before {
		t.Errorf("trash: %v", err)
	}
	if v := f.view(); !strings.Contains(v, "─ Catálogo (0)") || !strings.Contains(v, "quitado: landing") {
		t.Errorf("after remove:\n%s", v)
	}
}

func TestRemoveRefused(t *testing.T) {
	f := setup(t)
	f.keys(t, "D") // basic is in progress
	v := f.view()
	if !strings.Contains(v, "error: «Basic Course» no está en el Catálogo") || strings.Contains(v, "¿Quitar") {
		t.Errorf("in-progress:\n%s", v)
	}
	f.keys(t, "c", "3", "D") // started, back in the Catálogo
	if v := f.view(); !strings.Contains(v, "ya fue empezado") || strings.Contains(v, "¿Quitar") {
		t.Errorf("started:\n%s", v)
	}
	if !strings.Contains(f.view(), "quitar (Catálogo, sin empezar)") {
		t.Error("help lacks D")
	}
}

func TestOpenAndAdd(t *testing.T) {
	f := setup(t)
	f.keys(t, "enter")
	f.keys(t, "tab", "down", "enter")
	f.keys(t, "o")
	want := []string{
		"https://example.com/courses/basic/basics/",
		"https://example.com/courses/basic/deep-dive/",
		"obsidian://open?vault=" + filepath.Base(f.m.o.VaultPath) + "&file=Cursos%2Fbasic",
	}
	if strings.Join(f.opened, "\n") != strings.Join(want, "\n") {
		t.Errorf("opened = %q", f.opened)
	}

	f.keys(t, "a")
	for _, r := range "https://master.dev/courses/new/" {
		f.keys(t, string(r))
	}
	f.keys(t, "enter")
	got := f.read(t, "new.md")
	if !strings.Contains(got, "status: catalog") || !strings.Contains(got, "added: 2026-01-08") {
		t.Errorf("new note:\n%s", got)
	}
	if v := f.view(); !strings.Contains(v, "importado new") || !strings.Contains(v, "▶ New Course") {
		t.Errorf("after add:\n%s", v)
	}
	f.keys(t, "a")
	for _, r := range "https://master.dev/courses/basic/" {
		f.keys(t, string(r))
	}
	f.keys(t, "enter")
	if v := f.view(); !strings.Contains(v, "error: ya existe basic.md") {
		t.Errorf("duplicate add:\n%s", v)
	}
	f.keys(t, "a")
	for _, r := range "https://youtu.be/vid0000001a?list=PLtest0001" {
		f.keys(t, string(r))
	}
	f.keys(t, "enter")
	if got := f.read(t, "go-en-youtube.md"); !strings.Contains(got, "source: youtube\n") {
		t.Errorf("youtube note:\n%s", got)
	}
	if v := f.view(); !strings.Contains(v, "importado go-en-youtube") || !strings.Contains(v, "▶ Go en YouTube") {
		t.Errorf("after youtube add:\n%s", v)
	}
}

func TestAddFailed(t *testing.T) {
	f := setup(t)
	f.m.o.Failed = importer.FailLog{Path: filepath.Join(t.TempDir(), "add-failed.log")}
	good := f.m.o.Fetch
	add := func(u string) {
		f.keys(t, "a")
		for _, r := range u {
			f.keys(t, string(r))
		}
		f.keys(t, "enter")
	}
	count := func(want int) {
		t.Helper()
		if l, err := f.m.o.Failed.Pending(); err != nil || len(l) != want {
			t.Errorf("pending = %v, %v; want %d", l, err, want)
		}
	}
	f.m.o.Fetch = func(string, importer.Progress) (*core.Imported, error) { return nil, errors.New("sin red") }
	add("https://master.dev/courses/new/")
	if v := f.view(); !strings.Contains(v, "error: sin red") {
		t.Errorf("failed add:\n%s", v)
	}
	count(1)
	add("https://example.com/x") // rejected before fetching
	count(2)
	f.m.o.Fetch = good
	add("https://master.dev/courses/new/")
	count(1)
}

func TestAddStage(t *testing.T) {
	f := setup(t)
	f.m.busy, f.m.label = true, "demo"
	f.m.Update(stageMsg{importer.StageLessons})
	if v := f.view(); !strings.Contains(v, "importando demo") || !strings.Contains(v, "leyendo lecciones…") {
		t.Errorf("busy view:\n%s", v)
	}
	stages := []string{"consultando la fuente", "leyendo lecciones", "guardando"}
	for _, ok := range []bool{true, false} {
		f.m.busy = true
		f.m.Update(stageMsg{importer.StageSaving})
		msg := addedMsg{text: "importado demo"}
		if !ok {
			msg = addedMsg{err: errors.New("sin red")}
		}
		f.m.Update(msg)
		v := f.view()
		for _, s := range stages {
			if strings.Contains(v, s) {
				t.Errorf("ok=%v: stage %q still shown:\n%s", ok, s, v)
			}
		}
		if f.m.stage != 0 || f.m.busy {
			t.Errorf("ok=%v: stage=%v busy=%v", ok, f.m.stage, f.m.busy)
		}
	}
}

func TestObsidianURI(t *testing.T) {
	got := ObsidianURI("/home/u/Documentos/Obsidian Vault/", "/home/u/Documentos/Obsidian Vault/4 Resources/Learning/Courses/claude-code.md")
	want := "obsidian://open?vault=Obsidian%20Vault&file=4%20Resources%2FLearning%2FCourses%2Fclaude-code"
	if got != want {
		t.Errorf("got %s", got)
	}
}
