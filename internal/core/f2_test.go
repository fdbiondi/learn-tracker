package core

import (
	"strings"
	"testing"
)

func body(n *Note) string {
	b := string(n.Bytes())
	return b[strings.Index(b[4:], "\n---\n")+9:]
}

func TestExtSessionLifecycle(t *testing.T) {
	n := read(t, "basic.md")
	s := ExtSession{Date: "2026-02-01", Start: "21:12"}
	if err := n.StartExtSession(s); err != nil {
		t.Fatal(err)
	}
	if err := n.StartExtSession(s); err != nil { // idempotent
		t.Fatal(err)
	}
	if !strings.Contains(body(n), "## Sesiones\n- 2026-02-01 21:12–21:12 · ext\n- 2026-01-05 · manual") {
		t.Fatalf("start:\n%s", body(n))
	}
	items, _ := n.Mark(MarkOptions{Lesson: 3, Date: s.Date})
	if err := n.AddExtSessionItems(s, "21:30", items); err != nil {
		t.Fatal(err)
	}
	items, _ = n.Mark(MarkOptions{Lesson: 4, At: "9:15", Date: s.Date})
	n.AddExtSessionItems(s, "21:40", items)
	removed, err := n.EndExtSession(s, "21:45")
	if err != nil || removed {
		t.Fatal(removed, err)
	}
	want := "- 2026-02-01 21:12–21:45 · ext · L3 ✅ · L4 → 9:15\n"
	if !strings.Contains(body(n), "## Sesiones\n"+want) {
		t.Fatalf("end:\n%s", body(n))
	}
	if n.LastSessionDate() != "2026-02-01" {
		t.Error("last session", n.LastSessionDate())
	}
}

func TestExtSessionEmptyIsRemoved(t *testing.T) {
	n := read(t, "basic.md")
	orig := string(n.Bytes())
	s := ExtSession{Date: "2026-02-01", Start: "08:00"}
	n.StartExtSession(s)
	removed, err := n.EndExtSession(s, "08:30")
	if err != nil || !removed {
		t.Fatal(removed, err)
	}
	if string(n.Bytes()) != orig {
		t.Fatalf("note changed:\n%s", n.Bytes())
	}
	// Ending a session that never started (e.g. lost line) and has no items.
	if removed, _ := n.EndExtSession(ExtSession{Date: "2026-02-01", Start: "09:00"}, "09:10"); !removed || string(n.Bytes()) != orig {
		t.Fatal("missing session should leave nothing")
	}
}

func TestExtSessionCreatesSection(t *testing.T) {
	n, err := ParseNote([]byte("---\ntype: course\n---\n\n## 1 · A\n- [ ] 01 A · 1:00\n"))
	if err != nil {
		t.Fatal(err)
	}
	s := ExtSession{Date: "2026-02-01", Start: "10:00"}
	n.AddExtSessionItems(s, "10:05", []string{"L1 ✅"})
	if !strings.HasSuffix(body(n), "- [ ] 01 A · 1:00\n\n## Sesiones\n- 2026-02-01 10:00–10:05 · ext · L1 ✅\n") {
		t.Fatalf("%q", body(n))
	}
	if err := n.StartExtSession(ExtSession{Date: "2026-2-1", Start: "10:00"}); err == nil {
		t.Error("bad date accepted")
	}
}

func TestFindByURL(t *testing.T) {
	notes := []*Note{read(t, "basic.md"), read(t, "landing.md")}
	n, err := FindByURL(notes, "https://example.com/courses/basic")
	if err != nil || n != notes[0] {
		t.Fatal(n, err)
	}
	if _, err := FindByURL(notes, "https://example.com/courses/other/"); err != ErrNotFound {
		t.Error(err)
	}
	l, err := n.LessonByURL("/courses/basic/setup/?t=10#x")
	if err != nil || l.Num != 2 {
		t.Fatal(l, err)
	}
	if _, err := n.LessonByURL("/courses/basic/nope/"); err == nil {
		t.Error("missing lesson found")
	}
}

func TestFillLessons(t *testing.T) {
	n := read(t, "landing.md")
	ch := []ChapterInfo{
		{Title: "Intro (player)", Dur: 967, Lessons: []LessonInfo{{Title: "Welcome", URL: "https://m/c/l/welcome/", Dur: 123}, {Title: "Setup", URL: "https://m/c/l/setup/", Dur: 844}}},
		{Title: "Middle", Dur: 4279, Lessons: []LessonInfo{{Title: "Deep", URL: "https://m/c/l/deep/", Dur: 4279}}},
		{Title: "End", Dur: 20, Lessons: []LessonInfo{{Title: "Bye", URL: "https://m/c/l/bye/", Dur: 20}}},
	}
	if err := n.FillLessons(ch[:2]); err == nil {
		t.Error("chapter count mismatch accepted")
	}
	if err := n.FillLessons(ch); err != nil {
		t.Fatal(err)
	}
	want := `
## 1 · Introduction · 16:07
- [ ] 01 [Welcome](https://m/c/l/welcome/) · 2:03
- [ ] 02 [Setup](https://m/c/l/setup/) · 14:04

## 2 · Middle · 1:11:19
- [ ] 03 [Deep](https://m/c/l/deep/) · 1:11:19

## 3 · Wrapping Up · 0:20
- [ ] 04 [Bye](https://m/c/l/bye/) · 0:20

## Sesiones
`
	if body(n) != want {
		t.Fatalf("got:\n%s", body(n))
	}
	if s := n.Summarize(); s.Lessons != 4 || s.Total != 967+4279+20 {
		t.Errorf("summary %+v", s)
	}
	if err := n.FillLessons(ch); err == nil {
		t.Error("second fill accepted")
	}
}
