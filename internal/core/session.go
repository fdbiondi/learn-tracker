package core

import (
	"fmt"
	"regexp"
	"strings"
)

// Extension sessions (2b): while the "Registrando esta sesión" toggle is on,
// the note has a live line "- 2026-12-09 21:12–21:40 · ext · L4 ✅ · L5 → 9:15".
// The line is created when the session starts, every mark appends items and
// moves the end time, and a session that ends without items is removed.

var (
	reClock   = regexp.MustCompile(`^\d{2}:\d{2}$`)
	reExtLine = regexp.MustCompile(`^- (\d{4}-\d{2}-\d{2}) (\d{2}:\d{2})–(\d{2}:\d{2}) · ext(?: · (.*))?$`)
)

// ExtSession identifies a live session line: start date and time (HH:MM).
type ExtSession struct {
	Date  string
	Start string
}

func (s ExtSession) validate() error {
	if !reDate.MatchString(s.Date) || !reClock.MatchString(s.Start) {
		return fmt.Errorf("sesión inválida: %q %q", s.Date, s.Start)
	}
	return nil
}

var reDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func (n *Note) extLine(s ExtSession) int {
	return n.findSessionLine(func(line string) bool {
		m := reExtLine.FindStringSubmatch(line)
		return m != nil && m[1] == s.Date && m[2] == s.Start
	})
}

func renderExt(s ExtSession, end, items string) string {
	line := fmt.Sprintf("- %s %s–%s · ext", s.Date, s.Start, end)
	if items != "" {
		line += " · " + items
	}
	return line
}

// StartExtSession creates the live line (end = start). It does nothing if
// the line already exists.
func (n *Note) StartExtSession(s ExtSession) error {
	if err := s.validate(); err != nil {
		return err
	}
	n.flushLessons()
	if n.extLine(s) >= 0 {
		return nil
	}
	n.insertSessionLine(renderExt(s, s.Start, ""))
	return nil
}

// AddExtSessionItems appends items to the live line and sets its end time,
// creating the line if it is missing.
func (n *Note) AddExtSessionItems(s ExtSession, end string, items []string) error {
	if err := s.validate(); err != nil {
		return err
	}
	if !reClock.MatchString(end) {
		return fmt.Errorf("hora inválida: %q", end)
	}
	n.flushLessons()
	i := n.extLine(s)
	if i < 0 {
		n.insertSessionLine(renderExt(s, end, strings.Join(items, " · ")))
		return nil
	}
	m := reExtLine.FindStringSubmatch(n.body[i])
	all := m[4]
	if len(items) > 0 {
		if all != "" {
			all += " · "
		}
		all += strings.Join(items, " · ")
	}
	n.body[i] = renderExt(s, end, all)
	n.parseBody()
	return nil
}

// EndExtSession sets the end time of the live line, or removes it if it has
// no items. It returns whether the line was removed.
func (n *Note) EndExtSession(s ExtSession, end string) (removed bool, err error) {
	if err := n.AddExtSessionItems(s, end, nil); err != nil {
		return false, err
	}
	i := n.extLine(s)
	if m := reExtLine.FindStringSubmatch(n.body[i]); m[4] != "" {
		return false, nil
	}
	n.body = append(n.body[:i], n.body[i+1:]...)
	n.parseBody()
	return true, nil
}
