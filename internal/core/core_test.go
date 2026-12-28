package core

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func read(t *testing.T, name string) *Note {
	t.Helper()
	n, err := ReadNote(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestDurations(t *testing.T) {
	for in, want := range map[string]int{"0:20": 20, "7:53": 473, "16:07": 967, "1:11:19": 4279, "75:00": 4500} {
		got, err := ParseDuration(in)
		if err != nil || got != want {
			t.Errorf("ParseDuration(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "7", "7:5", "7:60", "a:00", "1:2:03"} {
		if _, err := ParseDuration(bad); err == nil {
			t.Errorf("ParseDuration(%q) should fail", bad)
		}
	}
	for sec, want := range map[int]string{20: "0:20", 473: "7:53", 4279: "1:11:19", 3600: "1:00:00"} {
		if got := FormatDuration(sec); got != want {
			t.Errorf("FormatDuration(%d) = %q; want %q", sec, got, want)
		}
	}
	if got, _ := ParsePosition("-3:45", 473); got != 248 { // 7:53 − 3:45 = 4:08
		t.Errorf("ParsePosition(-3:45) = %d; want 248", got)
	}
	if got, _ := ParsePosition("9:15", -1); got != 555 {
		t.Errorf("ParsePosition(9:15) = %d", got)
	}
	if _, err := ParsePosition("-3:45", -1); err == nil {
		t.Error("remaining without duration should fail")
	}
	if _, err := ParsePosition("8:00", 473); err == nil {
		t.Error("position over duration should fail")
	}
}

func TestParseBasic(t *testing.T) {
	n := read(t, "basic.md")
	if len(n.Warnings) > 0 {
		t.Fatal(n.Warnings)
	}
	if len(n.Chapters) != 2 || len(n.Lessons()) != 5 {
		t.Fatalf("chapters=%d lessons=%d", len(n.Chapters), len(n.Lessons()))
	}
	l3, _ := n.Lesson(3)
	if l3.State != Started || l3.Pos != 180 || l3.Dur != 600 || l3.Title != "Basics" || !strings.HasSuffix(l3.URL, "/basics/") {
		t.Errorf("lesson 3 = %+v", l3)
	}
	l5, _ := n.Lesson(5)
	if l5.URL != "" || l5.Title != "Wrap up without link" {
		t.Errorf("lesson 5 = %+v", l5)
	}
	l1, _ := n.Lesson(1)
	if l1.Date != "2026-01-02" {
		t.Errorf("lesson 1 date = %q", l1.Date)
	}
	if got := n.Front.GetList("tags"); !reflect.DeepEqual(got, []string{"go", "testing"}) {
		t.Errorf("tags = %v", got)
	}
	if n.Title() != "Basic Course" || n.Status() != "in-progress" || n.Priority() != 0 {
		t.Errorf("title=%q status=%q prio=%d", n.Title(), n.Status(), n.Priority())
	}
	if n.LastSessionDate() != "2026-01-05" {
		t.Errorf("last session = %q", n.LastSessionDate())
	}
}

// A note whose summary is already right must be written back byte-for-byte.
func TestRoundTripUnchanged(t *testing.T) {
	for _, name := range []string{"basic.md"} {
		orig, _ := os.ReadFile(filepath.Join("testdata", name))
		n := read(t, name)
		changed, err := n.Recalc()
		if err != nil {
			t.Fatal(err)
		}
		if changed {
			t.Errorf("%s: Recalc changed a correct summary", name)
		}
		if got := string(n.Bytes()); got != string(orig) {
			t.Errorf("%s: round trip differs:\n%s", name, got)
		}
	}
}

func TestSummaryLoose(t *testing.T) {
	n := read(t, "loose.md")
	s := n.Summarize()
	if s.Total != 1800 || s.Watched != 600 || s.Progress != 33 || s.DoneLessons != 1 {
		t.Errorf("summary = %+v", s)
	}
	if s.Current == nil || s.Current.Num != 3 {
		t.Errorf("current = %+v", s.Current)
	}
	if _, err := n.Recalc(); err != nil {
		t.Fatal(err)
	}
	out := string(n.Bytes())
	for _, want := range []string{"\nprogress: 33\n", "\ncurrent_lesson: 3\n", "\nposition:\n", "\nremaining_min: 20\n", "tags:\n  - a\n  - b\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
}

func TestSummaryLanding(t *testing.T) {
	n := read(t, "landing.md")
	s := n.Summarize()
	if s.Total != 16*60+71*60+29*60+54 || s.Lessons != 0 || s.Current != nil {
		t.Errorf("summary = %+v", s)
	}
	if _, err := n.Recalc(); err != nil {
		t.Fatal(err)
	}
	if got := n.Front.Get("duration_min"); got != "117" {
		t.Errorf("duration_min = %q", got)
	}
}

func TestMark(t *testing.T) {
	cases := []struct {
		name  string
		opts  MarkOptions
		lines []string
		items []string
	}{
		{"single", MarkOptions{Lesson: 5},
			[]string{"- [ ] 04 [Deep Dive](https://example.com/courses/basic/deep-dive/) · 20:00", "- [x] 05 Wrap up without link · 5:00 ✅ 2026-02-01"},
			[]string{"L5 ✅"}},
		{"to", MarkOptions{Lesson: 4, To: true},
			[]string{"- [x] 03 [Basics](https://example.com/courses/basic/basics/) · 10:00 ✅ 2026-02-01", "- [x] 04 [Deep Dive](https://example.com/courses/basic/deep-dive/) · 20:00 ✅ 2026-02-01", "- [x] 01 [Welcome](https://example.com/courses/basic/welcome/) · 5:00 ✅ 2026-01-02"},
			[]string{"L3–L4 ✅"}},
		{"to-at-remaining", MarkOptions{Lesson: 4, To: true, At: "-5:00"},
			[]string{"- [x] 03 [Basics](https://example.com/courses/basic/basics/) · 10:00 ✅ 2026-02-01", "- [/] 04 [Deep Dive](https://example.com/courses/basic/deep-dive/) · 20:00 ⏸ 15:00"},
			[]string{"L3 ✅", "L4 → 15:00"}},
		{"at", MarkOptions{Lesson: 3, At: "9:15"},
			[]string{"- [/] 03 [Basics](https://example.com/courses/basic/basics/) · 10:00 ⏸ 9:15"},
			[]string{"L3 → 9:15"}},
		{"undo", MarkOptions{Lesson: 2, Undo: true},
			[]string{"- [ ] 02 [Setup](https://example.com/courses/basic/setup/) · 10:00"},
			nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := read(t, "basic.md")
			c.opts.Date = "2026-02-01"
			items, err := n.Mark(c.opts)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(items, c.items) {
				t.Errorf("items = %q; want %q", items, c.items)
			}
			out := string(n.Bytes())
			for _, l := range c.lines {
				if !strings.Contains(out, l+"\n") {
					t.Errorf("missing line %q in\n%s", l, out)
				}
			}
		})
	}
}

func TestMarkErrors(t *testing.T) {
	n := read(t, "basic.md")
	if _, err := n.Mark(MarkOptions{Lesson: 99}); err == nil {
		t.Error("unknown lesson should fail")
	}
	if _, err := n.Mark(MarkOptions{Lesson: 1, Undo: true, To: true}); err == nil {
		t.Error("--undo with --to should fail")
	}
	if _, err := n.Mark(MarkOptions{Lesson: 1, At: "6:00"}); err == nil {
		t.Error("position over duration should fail")
	}
}

func TestSessions(t *testing.T) {
	n := read(t, "basic.md")
	n.AddSessionItems("2026-02-01", []string{"L4 ✅"})
	n.AddSessionItems("2026-02-01", []string{"L5 → 1:00"})
	if _, err := n.Recalc(); err != nil {
		t.Fatal(err)
	}
	out := string(n.Bytes())
	want := "## Sesiones\n- 2026-02-01 · manual · L4 ✅ · L5 → 1:00\n- 2026-01-05 · manual · L3 → 3:00\n"
	if !strings.Contains(out, want) {
		t.Errorf("sessions:\n%s", out)
	}
	if !strings.Contains(out, "\nlast_session: 2026-02-01\n") || !strings.HasSuffix(out, "## Links\n- [Repo](https://example.com/repo)\n") {
		t.Errorf("note:\n%s", out)
	}

	l := read(t, "loose.md")
	l.AddSessionItems("2026-02-01", []string{"L1 ✅"})
	if out := string(l.Bytes()); !strings.HasSuffix(out, "- [/] 03 Three · 10:00\n\n## Sesiones\n- 2026-02-01 · manual · L1 ✅\n") {
		t.Errorf("new section:\n%s", out)
	}
}

func TestFrontmatterSet(t *testing.T) {
	n := read(t, "loose.md")
	if _, err := n.Front.Set("tags", "", Plain); err != nil {
		t.Fatal(err)
	}
	if _, err := n.Front.Set("title", "Nuevo: título", Quoted); err != nil {
		t.Fatal(err)
	}
	if _, err := n.Front.Set("extra", "1", Plain); err != nil {
		t.Fatal(err)
	}
	want := "type: course\ntitle: \"Nuevo: título\"\nstatus: wishlist\npriority: 2\ntags:\nchapters:\n"
	if got := n.Front.String(); !strings.HasPrefix(got, want) || !strings.HasSuffix(got, "last_session:\nextra: 1\n") {
		t.Errorf("frontmatter:\n%s", got)
	}
}

func TestSetStatus(t *testing.T) {
	mk := func(slug, status, prio string) *Note {
		n, err := ParseNote([]byte("---\ntype: course\nstatus: " + status + "\npriority: " + prio + "\nstarted:\nfinished:\n---\n"))
		if err != nil {
			t.Fatal(err)
		}
		n.Path = slug + ".md"
		return n
	}
	a, b, c, d := mk("a", "wishlist", "1"), mk("b", "wishlist", "2"), mk("c", "wishlist", "3"), mk("d", "catalog", "")
	all := []*Note{a, b, c, d}

	changed, err := SetStatus(all, d, "wishlist", 1, "2026-02-01")
	if err != nil {
		t.Fatal(err)
	}
	prios := func() string {
		var s []string
		for _, n := range Wishlist(all) {
			s = append(s, n.Slug()+n.Front.Get("priority"))
		}
		return strings.Join(s, " ")
	}
	if got := prios(); got != "d1 a2 b3 c4" || len(changed) != 4 {
		t.Errorf("after wish d 1: %s (changed %d)", got, len(changed))
	}
	if _, err := SetStatus(all, a, "in-progress", 0, "2026-02-01"); err != nil {
		t.Fatal(err)
	}
	if got := prios(); got != "d1 b2 c3" || a.Front.Get("priority") != "" || a.Front.Get("started") != "2026-02-01" {
		t.Errorf("after start a: %s, a=%q", got, a.Front.String())
	}
	if _, err := SetStatus(all, d, "wishlist", 3, "2026-02-01"); err != nil {
		t.Fatal(err)
	}
	if got := prios(); got != "b1 c2 d3" {
		t.Errorf("after prio d 3: %s", got)
	}
	if _, err := SetStatus(all, b, "done", 0, "2026-02-01"); err != nil {
		t.Fatal(err)
	}
	if b.Front.Get("finished") != "2026-02-01" || prios() != "c1 d2" {
		t.Errorf("after done b: %s / %s", b.Front.String(), prios())
	}
	if _, err := SetStatus(all, b, "nope", 0, ""); err == nil {
		t.Error("invalid status should fail")
	}
}

func TestFind(t *testing.T) {
	var all []*Note
	for _, s := range []string{"kubernetes", "kotlin", "claude-code"} {
		all = append(all, &Note{Path: s + ".md"})
	}
	if n, err := Find(all, "kube"); err != nil || n.Slug() != "kubernetes" {
		t.Errorf("kube: %v %v", n, err)
	}
	if _, err := Find(all, "k"); err == nil || !strings.Contains(err.Error(), "ambiguo") {
		t.Errorf("k: %v", err)
	}
	if _, err := Find(all, "rust"); err == nil {
		t.Error("rust should fail")
	}
}

func TestNewNote(t *testing.T) {
	ci := CourseInfo{
		Slug: "demo", Source: "master.dev", URL: "https://master.dev/courses/demo/",
		Title: "Demo: The Course", Teacher: "Grace Hopper", Cover: "https://cdn/x.jpg",
		Tags: []string{"devops", "machine learning"},
		Chapters: []ChapterInfo{
			{Title: "Intro", Dur: 407, Lessons: []LessonInfo{{Title: "Hello", URL: "https://master.dev/courses/demo/hello/", Dur: 407}}},
			{Title: "Empty", Dur: -1},
		},
	}
	n, err := NewNote(ci, "2026-02-01")
	if err != nil {
		t.Fatal(err)
	}
	out := string(n.Bytes())
	for _, want := range []string{
		"title: \"Demo: The Course\"\naliases: [\"Demo: The Course\"]\n",
		"tags: [devops, \"machine learning\"]\nadded: 2026-02-01\n",
		"# ── resumen calculado por la app (no editar a mano) ──\nchapters: 2\nlessons: 1\n",
		"duration_min: 7\n", "current_lesson: 1\n",
		"\n## 1 · Intro · 6:47\n- [ ] 01 [Hello](https://master.dev/courses/demo/hello/) · 6:47\n\n## 2 · Empty\n\n## Sesiones\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if len(n.Warnings) > 0 {
		t.Error(n.Warnings)
	}
}

func TestStoreListAndWrite(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "_templates"), 0o755)
	b, _ := os.ReadFile(filepath.Join("testdata", "basic.md"))
	os.WriteFile(filepath.Join(dir, "basic.md"), b, 0o644)
	os.WriteFile(filepath.Join(dir, "_templates", "course.md"), b, 0o644)
	os.WriteFile(filepath.Join(dir, "other.md"), []byte("---\ntype: note\n---\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "plain.md"), []byte("no frontmatter"), 0o644)
	notes, errs := Store{Dir: dir}.List()
	if len(notes) != 1 || notes[0].Slug() != "basic" || len(errs) != 1 {
		t.Fatalf("notes=%d errs=%v", len(notes), errs)
	}
	n := notes[0]
	n.Mark(MarkOptions{Lesson: 4, Date: "2026-02-01"})
	if err := Write(n); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(n.Path)
	if !strings.Contains(string(got), "- [x] 04 [Deep Dive](https://example.com/courses/basic/deep-dive/) · 20:00 ✅ 2026-02-01\n") {
		t.Errorf("written:\n%s", got)
	}
}
