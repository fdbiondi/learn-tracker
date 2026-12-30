package core

import (
	"testing"
	"time"
)

var staleToday = time.Date(2026, 3, 10, 23, 30, 0, 0, time.Local)

func staleNote(t *testing.T, title, status, started, last string) *Note {
	t.Helper()
	front := "title: " + title + "\nstatus: " + status + "\n"
	if started != "" {
		front += "started: " + started + "\n"
	}
	body := "\n## 1 · A\n- [ ] 01 One · 10:00\n"
	if last != "" {
		body += "\n## Sesiones\n- " + last + " · manual · L1\n"
	}
	return note(t, front, body)
}

func TestStaleThreshold(t *testing.T) {
	three := staleNote(t, "Tres", "in-progress", "2026-01-01", "2026-03-07")
	two := staleNote(t, "Dos", "in-progress", "2026-01-01", "2026-03-08")
	got := Stale([]*Note{three, two}, staleToday)
	if len(got) != 1 || got[0].Note != three || got[0].Days != 3 {
		t.Fatalf("stale = %+v", got)
	}
}

func TestStaleFromStarted(t *testing.T) {
	n := staleNote(t, "S", "in-progress", "2026-03-05", "")
	got := Stale([]*Note{n}, staleToday)
	if len(got) != 1 || got[0].Days != 5 {
		t.Fatalf("stale = %+v", got)
	}
	none := staleNote(t, "N", "in-progress", "", "")
	if got := Stale([]*Note{none}, staleToday); len(got) != 0 {
		t.Fatalf("no reference should not be stale: %+v", got)
	}
}

func TestStaleOnlyInProgress(t *testing.T) {
	var notes []*Note
	for _, s := range []string{"wishlist", "dropped", "done", "catalog"} {
		notes = append(notes, staleNote(t, s, s, "2026-01-01", "2026-01-05"))
	}
	if got := Stale(notes, staleToday); len(got) != 0 {
		t.Fatalf("stale = %+v", got)
	}
}

func TestStaleClearedBySessionAndStatus(t *testing.T) {
	n := staleNote(t, "A", "in-progress", "2026-01-01", "2026-03-01")
	if len(Stale([]*Note{n}, staleToday)) != 1 {
		t.Fatal("expected stale")
	}
	n.AddSessionItems("2026-03-10", []string{"L1 ✅"})
	if got := Stale([]*Note{n}, staleToday); len(got) != 0 {
		t.Fatalf("after session: %+v", got)
	}
	for _, st := range []string{"dropped", "wishlist"} {
		m := staleNote(t, "B", "in-progress", "2026-01-01", "2026-03-01")
		if _, err := SetStatus([]*Note{m}, m, st, 0, "2026-03-10"); err != nil {
			t.Fatal(err)
		}
		if got := Stale([]*Note{m}, staleToday); len(got) != 0 {
			t.Fatalf("after %s: %+v", st, got)
		}
	}
}

func TestStaleOrderAndMessage(t *testing.T) {
	x := staleNote(t, "X", "in-progress", "2026-01-01", "2026-03-06")
	y := staleNote(t, "Y", "in-progress", "2026-01-01", "2026-03-04")
	got := Stale([]*Note{x, y}, staleToday)
	if len(got) != 2 || got[0].Note != y {
		t.Fatalf("order = %+v", got)
	}
	s, b := StaleMessage(got)
	if s != "2 cursos quietos" || b != "Y (6 días), X (4 días)" {
		t.Errorf("message = %q %q", s, b)
	}
	if s, _ := StaleMessage(got[:1]); s != "1 curso quieto" {
		t.Errorf("summary = %q", s)
	}
	if s, b := StaleMessage(nil); s != "" || b != "" {
		t.Errorf("empty = %q %q", s, b)
	}
	if StaleLabel(4) != "quieto hace 4 días" {
		t.Error(StaleLabel(4))
	}
}
