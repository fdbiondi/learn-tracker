package core

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// StaleDays is how many idle days make an in-progress course "quieto".
const StaleDays = 3

// StaleCourse is an in-progress course that has been idle for StaleDays or more.
type StaleCourse struct {
	Note *Note
	Days int
}

// IdleDays returns the calendar days since the course was last studied: the
// last session or, with none, the "started" date. ok is false when there is no
// readable reference date. A future date gives 0.
func (n *Note) IdleDays(today time.Time) (int, bool) {
	ref := n.LastSessionDate()
	if ref == "" {
		ref = n.Front.Get("started")
	}
	if ref == "" {
		return 0, false
	}
	t, err := time.Parse("2006-01-02", ref)
	if err != nil {
		return 0, false
	}
	a := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	days := int(a.Sub(t).Hours() / 24)
	if days < 0 {
		days = 0
	}
	return days, true
}

// Stale returns the in-progress courses idle for StaleDays or more, most idle
// first, then by title.
func Stale(notes []*Note, today time.Time) []StaleCourse {
	var out []StaleCourse
	for _, n := range notes {
		if n.Status() != "in-progress" {
			continue
		}
		if d, ok := n.IdleDays(today); ok && d >= StaleDays {
			out = append(out, StaleCourse{Note: n, Days: d})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Days != out[j].Days {
			return out[i].Days > out[j].Days
		}
		return strings.ToLower(out[i].Note.Title()) < strings.ToLower(out[j].Note.Title())
	})
	return out
}

// StaleLabel is the mark text: "quieto hace 4 días".
func StaleLabel(days int) string {
	return fmt.Sprintf("quieto hace %d días", days)
}

// StaleMessage builds the notification: "2 cursos quietos" and
// "X (4 días), Y (6 días)". Both are empty for an empty list.
func StaleMessage(list []StaleCourse) (summary, body string) {
	if len(list) == 0 {
		return "", ""
	}
	if len(list) == 1 {
		summary = "1 curso quieto"
	} else {
		summary = fmt.Sprintf("%d cursos quietos", len(list))
	}
	parts := make([]string, len(list))
	for i, s := range list {
		parts[i] = fmt.Sprintf("%s (%d días)", s.Note.Title(), s.Days)
	}
	return summary, strings.Join(parts, ", ")
}
