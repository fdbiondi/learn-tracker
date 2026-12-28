package core

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Stats (F3). Study time is counted "by content" from "## Sesiones":
//   - "Ln ✅" adds the lesson duration minus the progress already counted for
//     that lesson in earlier sessions (lessons without duration add 0);
//   - "Ln → 9:15" adds 9:15 minus the progress already counted (never < 0).
//
// Ranges ("L1–L3 ✅") count every lesson. The pace is the time of the last 4
// weeks (today and the 27 days before) divided by 4; "this week" is today and
// the 6 days before. Estimated arrivals put the in-progress courses in the
// order of "Salidas" and then the wishlist by priority, one after the other.

// Stamp is one session line of a course ("sello").
type Stamp struct {
	Note  *Note
	Date  string // YYYY-MM-DD
	Start string // HH:MM, ext sessions only
	End   string
	Kind  string // ext | manual
	Items []string
	Sec   int // study time by content
}

// Arrival is the estimated arrival of a course.
type Arrival struct {
	Note      *Note
	Remaining int       // seconds
	Date      time.Time // zero if there is no pace
}

// Stats is the result of ComputeStats.
type Stats struct {
	Week     int     // seconds studied in the last 7 days
	Pace     int     // seconds per week (last 4 weeks / 4)
	Stamps   []Stamp // last 7 days, newest first
	Salidas  []*Note // in-progress courses in departure order
	Arrivals map[*Note]Arrival
}

var (
	reSessionLine = regexp.MustCompile(`^- (\d{4}-\d{2}-\d{2})(?: (\d{2}:\d{2})–(\d{2}:\d{2}))? · (ext|manual)(?: · (.*))?$`)
	reItemDone    = regexp.MustCompile(`^L(\d+)(?:–L(\d+))?( ✅)?$`)
	reItemPos     = regexp.MustCompile(`^L(\d+) → (\d+(?::\d{2}){1,2})$`)
)

// Stamps returns the session lines of the note with their study time, newest
// first (date, then start time).
func (n *Note) Stamps() []Stamp {
	if n.sessionsAt < 0 {
		return nil
	}
	var out []Stamp
	for _, line := range n.body[n.sessionsAt+1 : n.sessionsEnd] {
		m := reSessionLine.FindStringSubmatch(strings.TrimRight(line, " "))
		if m == nil {
			continue
		}
		s := Stamp{Note: n, Date: m[1], Start: m[2], End: m[3], Kind: m[4]}
		if m[5] != "" {
			s.Items = strings.Split(m[5], " · ")
		}
		out = append(out, s)
	}
	// Oldest first to count progress; file order is newest first, so the
	// reverse keeps the original order within a day.
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date < out[j].Date
		}
		return out[i].Start < out[j].Start
	})
	dur := map[int]int{}
	for _, l := range n.Lessons() {
		dur[l.Num] = l.Dur
	}
	seen := map[int]int{} // progress already counted per lesson
	for i := range out {
		var pending []int
		for _, it := range out[i].Items {
			it = strings.TrimSpace(it)
			if m := reItemPos.FindStringSubmatch(it); m != nil {
				num, _ := strconv.Atoi(m[1])
				pos, _ := ParseDuration(m[2])
				out[i].Sec += max(pos-seen[num], 0)
				seen[num] = pos
				continue
			}
			m := reItemDone.FindStringSubmatch(it)
			if m == nil {
				pending = nil
				continue
			}
			from, _ := strconv.Atoi(m[1])
			to := from
			if m[2] != "" {
				to, _ = strconv.Atoi(m[2])
			}
			for k := from; k <= to; k++ {
				pending = append(pending, k)
			}
			if m[3] == "" {
				continue // "L1–L3 · L5 ✅": the ✅ comes with the last part
			}
			for _, num := range pending {
				if d := dur[num]; d > 0 {
					out[i].Sec += max(d-seen[num], 0)
					seen[num] = max(seen[num], d)
				}
			}
			pending = nil
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// Salidas returns the in-progress courses, most recently studied first
// (last_session), then by title.
func Salidas(notes []*Note) []*Note {
	var out []*Note
	for _, n := range notes {
		if n.Status() == "in-progress" {
			out = append(out, n)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		li, lj := out[i].LastSessionDate(), out[j].LastSessionDate()
		if li != lj {
			return li > lj
		}
		return strings.ToLower(out[i].Title()) < strings.ToLower(out[j].Title())
	})
	return out
}

// ComputeStats computes week time, pace, stamps and arrivals for today.
func ComputeStats(notes []*Note, today time.Time) Stats {
	day := func(off int) string { return today.AddDate(0, 0, -off).Format("2006-01-02") }
	weekFrom, monthFrom, to := day(6), day(27), day(0)
	st := Stats{Arrivals: map[*Note]Arrival{}}
	month := 0
	for _, n := range notes {
		for _, s := range n.Stamps() {
			if s.Date > to || s.Date < monthFrom {
				continue
			}
			month += s.Sec
			if s.Date >= weekFrom {
				st.Week += s.Sec
				st.Stamps = append(st.Stamps, s)
			}
		}
	}
	sort.SliceStable(st.Stamps, func(i, j int) bool {
		a, b := st.Stamps[i], st.Stamps[j]
		if a.Date != b.Date {
			return a.Date > b.Date
		}
		return a.Start > b.Start
	})
	st.Pace = roundDiv(month, 4)
	st.Salidas = Salidas(notes)
	cum := 0
	for _, n := range append(append([]*Note{}, st.Salidas...), Wishlist(notes)...) {
		rem := n.Summarize().Remaining
		cum += rem
		a := Arrival{Note: n, Remaining: rem}
		if st.Pace > 0 {
			days := int(math.Ceil(float64(cum) * 7 / float64(st.Pace)))
			a.Date = time.Date(today.Year(), today.Month(), today.Day()+days, 0, 0, 0, 0, today.Location())
		}
		st.Arrivals[n] = a
	}
	return st
}

// FormatShort renders seconds rounded to the minute as "23m" or "3h51".
func FormatShort(sec int) string {
	m := roundDiv(max(sec, 0), 60)
	if m < 60 {
		return fmt.Sprintf("%dm", m)
	}
	return fmt.Sprintf("%dh%02d", m/60, m%60)
}

var (
	esMonths = []string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"}
	esDays   = []string{"dom", "lun", "mar", "mié", "jue", "vie", "sáb"}
)

// FormatDay renders a date as "18 dic"; with weekday, "vie 18 dic".
func FormatDay(t time.Time, weekday bool) string {
	s := fmt.Sprintf("%02d %s", t.Day(), esMonths[t.Month()-1])
	if weekday {
		s = esDays[t.Weekday()] + " " + s
	}
	return s
}

// FormatArrival is FormatDay plus the year when it is not today's year
// ("15 feb 2028").
func FormatArrival(t, today time.Time, weekday bool) string {
	s := FormatDay(t, weekday)
	if t.Year() != today.Year() {
		s += fmt.Sprintf(" %d", t.Year())
	}
	return s
}
