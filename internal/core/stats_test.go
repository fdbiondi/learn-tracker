package core

import (
	"strings"
	"testing"
	"time"
)

func note(t *testing.T, front, body string) *Note {
	t.Helper()
	n, err := ParseNote([]byte("---\ntype: course\n" + front + "---\n" + body))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

const statsBody = `
## 1 · A · 40:00
- [x] 01 One · 10:00 ✅ 2026-02-01
- [x] 02 Two · 10:00 ✅ 2026-02-01
- [x] 03 Three · 10:00 ✅ 2026-02-02
- [/] 04 Four · 10:00 ⏸ 6:00
- [ ] 05 Five
- [ ] 06 Six · 10:00

## Sesiones
- 2026-02-03 · manual · L4 → 6:00
- 2026-02-02 18:00–18:30 · ext · L3 ✅ · L4 → 2:00
- 2026-02-02 · manual · L3 → 4:00
- 2026-02-01 · manual · L1 · L2 ✅ · L5 ✅
`

func TestStampsByContent(t *testing.T) {
	n := note(t, "title: S\nstatus: in-progress\n", statsBody)
	got := n.Stamps()
	if len(got) != 4 {
		t.Fatalf("stamps = %d", len(got))
	}
	// Newest first: 02-03 manual, 02-02 ext (18:00), 02-02 manual (no time), 02-01.
	want := []struct {
		date, kind string
		sec        int
	}{
		{"2026-02-03", "manual", 4 * 60},  // 6:00 − 2:00 already counted
		{"2026-02-02", "ext", 6*60 + 120}, // L3: 10:00 − 4:00; L4 → 2:00
		{"2026-02-02", "manual", 4 * 60},  // L3 → 4:00
		{"2026-02-01", "manual", 20 * 60}, // L1 + L2; L5 has no duration
	}
	for i, w := range want {
		if got[i].Date != w.date || got[i].Kind != w.kind || got[i].Sec != w.sec {
			t.Errorf("stamp %d = %s %s %d, want %s %s %d", i, got[i].Date, got[i].Kind, got[i].Sec, w.date, w.kind, w.sec)
		}
	}
	if got[1].Start != "18:00" || strings.Join(got[1].Items, "|") != "L3 ✅|L4 → 2:00" {
		t.Errorf("ext stamp = %+v", got[1])
	}
}

func TestStampsRangeAndBackwards(t *testing.T) {
	n := note(t, "title: R\n", `
## 1 · A
- [x] 01 One · 10:00
- [x] 02 Two · 10:00
- [x] 03 Three · 10:00

## Sesiones
- 2026-02-03 · manual · L1 → 1:00
- 2026-02-02 · manual · L1–L3 ✅
- 2026-02-01 · manual · L2 → 5:00
`)
	got := n.Stamps()
	// 02-01: 5:00; 02-02: 30:00 − 5:00 counted = 25:00; 02-03: going back adds 0.
	if got[2].Sec != 300 || got[1].Sec != 1500 || got[0].Sec != 0 {
		t.Errorf("secs = %d %d %d", got[2].Sec, got[1].Sec, got[0].Sec)
	}
}

func TestComputeStats(t *testing.T) {
	today := time.Date(2026, 2, 28, 12, 0, 0, 0, time.UTC)
	a := note(t, "title: Alpha\nstatus: in-progress\n", `
## 1 · A
- [x] 01 One · 1:00:00
- [ ] 02 Two · 1:00:00

## Sesiones
- 2026-02-27 · manual · L1 ✅
`)
	b := note(t, "title: Beta\nstatus: in-progress\n", `
## 1 · B
- [x] 01 One · 2:00:00
- [ ] 02 Two · 2:00:00

## Sesiones
- 2026-02-10 · manual · L1 ✅
- 2026-01-20 · manual · L2 → 30:00
`)
	w2 := note(t, "title: Wish two\nstatus: wishlist\npriority: 2\n", "\n## 1 · W\n- [ ] 01 One · 1:00:00\n")
	w1 := note(t, "title: Wish one\nstatus: wishlist\npriority: 1\n", "\n## 1 · W\n- [ ] 01 One · 1:00:00\n")
	cat := note(t, "title: Cat\nstatus: catalog\n", "\n## 1 · C\n- [ ] 01 One · 1:00:00\n")
	st := ComputeStats([]*Note{b, w2, cat, a, w1}, today)

	if st.Week != 3600 {
		t.Errorf("week = %d", st.Week)
	}
	// Last 4 weeks (from 02-01): Alpha 1h + Beta 2h (the January item is out).
	if st.Pace != 3*3600/4 {
		t.Errorf("pace = %d", st.Pace)
	}
	if len(st.Stamps) != 1 || st.Stamps[0].Note != a {
		t.Errorf("stamps = %+v", st.Stamps)
	}
	if len(st.Salidas) != 2 || st.Salidas[0] != a || st.Salidas[1] != b {
		t.Fatalf("salidas = %v", st.Salidas)
	}
	// Remaining: Alpha 1h, Beta 2h, Wish one 1h, Wish two 1h; pace 45m/week.
	want := map[*Note]string{a: "2026-03-10", b: "2026-03-28", w1: "2026-04-07", w2: "2026-04-16"}
	for n, d := range want {
		if got := st.Arrivals[n].Date.Format("2006-01-02"); got != d {
			t.Errorf("%s arrives %s, want %s", n.Title(), got, d)
		}
	}
	if _, ok := st.Arrivals[cat]; ok {
		t.Error("catalog course has an arrival")
	}

	none := ComputeStats([]*Note{w1}, today)
	if !none.Arrivals[w1].Date.IsZero() || none.Pace != 0 {
		t.Errorf("no pace: %+v", none)
	}
}

func TestFormatShortAndDay(t *testing.T) {
	for sec, want := range map[int]string{0: "0m", 89: "1m", 23 * 60: "23m", 3600: "1h00", 3*3600 + 51*60: "3h51"} {
		if got := FormatShort(sec); got != want {
			t.Errorf("FormatShort(%d) = %q, want %q", sec, got, want)
		}
	}
	d := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	if FormatDay(d, false) != "18 dic" || FormatDay(d, true) != "vie 18 dic" {
		t.Errorf("FormatDay = %q / %q", FormatDay(d, false), FormatDay(d, true))
	}
}

func TestFormatArrival(t *testing.T) {
	today := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	if got := FormatArrival(time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC), today, true); got != "vie 18 dic" {
		t.Errorf("same year: %q", got)
	}
	if got := FormatArrival(time.Date(2028, 2, 15, 0, 0, 0, 0, time.UTC), today, false); got != "15 feb 2028" {
		t.Errorf("other year: %q", got)
	}
}
