package core

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Lesson states (the checkbox character).
const (
	Pending = ' '
	Started = '/'
	Watched = 'x'
)

// Lesson is one "- [ ] NN [Title](url) · m:ss" line of the body.
type Lesson struct {
	Num   int
	Title string
	URL   string // empty if the title is not a link
	Dur   int    // seconds; -1 = unknown
	State byte
	Date  string // ✅ date, only for Watched
	Pos   int    // ⏸ elapsed seconds, only for Started; -1 = none
	Chap  *Chapter

	line  int // index in Note.body
	dirty bool
}

// Chapter is a "## N · Title · h:mm:ss" heading and its lessons.
type Chapter struct {
	Num     int
	Title   string
	Dur     int // seconds from the heading; -1 = none
	Lessons []*Lesson

	line int // index in Note.body
}

// Note is a course note (format 2b).
type Note struct {
	Path     string
	Front    *Frontmatter
	Chapters []*Chapter
	Warnings []string

	body        []string // body lines (after the closing ---)
	sessionsAt  int      // index of "## Sesiones" in body, -1 if none
	sessionsEnd int      // index after the last line of the section
}

var (
	reChapter  = regexp.MustCompile(`^## (\d+) · (.+?)(?: · (\d+(?::\d{2}){1,2}))?\s*$`)
	reLesson   = regexp.MustCompile(`^- \[([ /xX])\] (\d+) (.+?)(?: · (\d+(?::\d{2}){1,2}))?(?: ✅(?: (\d{4}-\d{2}-\d{2}))?)?(?: ⏸ (\d+(?::\d{2}){1,2}))?\s*$`)
	reLink     = regexp.MustCompile(`^\[(.*)\]\((.*)\)$`)
	reSessions = regexp.MustCompile(`^## Sesiones\s*$`)
	reHeading  = regexp.MustCompile(`^#{1,2} `)
	reSession  = regexp.MustCompile(`^- (\d{4}-\d{2}-\d{2})\b`)
)

// ReadNote reads and parses a note file.
func ReadNote(path string) (*Note, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	n, err := ParseNote(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	n.Path = path
	return n, nil
}

// ParseNote parses note text.
func ParseNote(b []byte) (*Note, error) {
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return nil, fmt.Errorf("falta el frontmatter (---)")
	}
	rest := text[4:]
	var front, body string
	if strings.HasPrefix(rest, "---\n") || rest == "---" {
		body = strings.TrimPrefix(strings.TrimPrefix(rest, "---"), "\n")
	} else {
		end := strings.Index(rest, "\n---\n")
		if end < 0 {
			if strings.HasSuffix(rest, "\n---") {
				end = len(rest) - 4
			} else {
				return nil, fmt.Errorf("frontmatter sin cerrar")
			}
		}
		front = rest[:end+1]
		body = rest[min(end+5, len(rest)):]
	}
	fm, err := parseFrontmatter(front)
	if err != nil {
		return nil, err
	}
	n := &Note{Front: fm}
	if body != "" {
		n.body = strings.Split(body, "\n")
	}
	n.parseBody()
	return n, nil
}

func (n *Note) parseBody() {
	n.Chapters = nil
	n.Warnings = nil
	n.sessionsAt, n.sessionsEnd = -1, -1
	var cur *Chapter
	inSessions := false
	for i, line := range n.body {
		if m := reChapter.FindStringSubmatch(line); m != nil {
			if inSessions {
				n.sessionsEnd = i
				inSessions = false
			}
			num, _ := strconv.Atoi(m[1])
			cur = &Chapter{Num: num, Title: m[2], Dur: -1, line: i}
			if m[3] != "" {
				cur.Dur, _ = ParseDuration(m[3])
			}
			n.Chapters = append(n.Chapters, cur)
			continue
		}
		if reSessions.MatchString(line) {
			cur = nil
			inSessions = true
			n.sessionsAt = i
			continue
		}
		if reHeading.MatchString(line) {
			cur = nil
			if inSessions {
				n.sessionsEnd = i
				inSessions = false
			}
			continue
		}
		if cur == nil || !strings.HasPrefix(line, "- [") {
			continue
		}
		m := reLesson.FindStringSubmatch(line)
		if m == nil {
			n.Warnings = append(n.Warnings, fmt.Sprintf("línea %q no tiene el formato de lección", line))
			continue
		}
		num, _ := strconv.Atoi(m[2])
		l := &Lesson{Num: num, Title: m[3], Dur: -1, State: m[1][0], Date: m[5], Pos: -1, Chap: cur, line: i}
		if l.State == 'X' {
			l.State = Watched
		}
		if lm := reLink.FindStringSubmatch(m[3]); lm != nil {
			l.Title, l.URL = lm[1], lm[2]
		}
		if m[4] != "" {
			l.Dur, _ = ParseDuration(m[4])
		}
		if m[6] != "" && l.State == Started {
			l.Pos, _ = ParseDuration(m[6])
		}
		cur.Lessons = append(cur.Lessons, l)
	}
	if inSessions {
		n.sessionsEnd = len(n.body)
	}
}

// Lessons returns all lessons in body order.
func (n *Note) Lessons() []*Lesson {
	var out []*Lesson
	for _, c := range n.Chapters {
		out = append(out, c.Lessons...)
	}
	return out
}

// Lesson returns the lesson with number num.
func (n *Note) Lesson(num int) (*Lesson, error) {
	for _, l := range n.Lessons() {
		if l.Num == num {
			return l, nil
		}
	}
	return nil, fmt.Errorf("no existe la lección %d", num)
}

// Slug is the file name without extension.
func (n *Note) Slug() string {
	return strings.TrimSuffix(filepath.Base(n.Path), ".md")
}

// Status returns the frontmatter status.
func (n *Note) Status() string { return n.Front.Get("status") }

// Title returns the title, or the slug if empty.
func (n *Note) Title() string {
	if t := n.Front.Get("title"); t != "" {
		return t
	}
	return n.Slug()
}

// Priority returns the priority (0 = none).
func (n *Note) Priority() int {
	p, _ := strconv.Atoi(n.Front.Get("priority"))
	return p
}

// Bytes renders the note.
func (n *Note) Bytes() []byte {
	n.flushLessons()
	var b bytes.Buffer
	b.WriteString("---\n")
	b.WriteString(n.Front.String())
	b.WriteString("---\n")
	b.WriteString(strings.Join(n.body, "\n"))
	return b.Bytes()
}

func (n *Note) flushLessons() {
	for _, l := range n.Lessons() {
		if l.dirty {
			n.body[l.line] = l.render()
			l.dirty = false
		}
	}
}

func (l *Lesson) render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "- [%c] %02d ", l.State, l.Num)
	if l.URL != "" {
		fmt.Fprintf(&b, "[%s](%s)", l.Title, l.URL)
	} else {
		b.WriteString(l.Title)
	}
	if l.Dur >= 0 {
		b.WriteString(" · " + FormatDuration(l.Dur))
	}
	switch l.State {
	case Watched:
		if l.Date != "" {
			b.WriteString(" ✅ " + l.Date)
		}
	case Started:
		if l.Pos >= 0 {
			b.WriteString(" ⏸ " + FormatDuration(l.Pos))
		}
	}
	return b.String()
}

// LastSessionDate returns the latest date in "## Sesiones" ("" if none).
func (n *Note) LastSessionDate() string {
	if n.sessionsAt < 0 {
		return ""
	}
	last := ""
	for _, line := range n.body[n.sessionsAt+1 : n.sessionsEnd] {
		if m := reSession.FindStringSubmatch(line); m != nil && m[1] > last {
			last = m[1]
		}
	}
	return last
}

// AddSessionItems appends items to today's "manual" line in "## Sesiones"
// (creating the line at the top of the section, or the section at the end).
func (n *Note) AddSessionItems(date string, items []string) {
	if len(items) == 0 {
		return
	}
	n.flushLessons()
	joined := strings.Join(items, " · ")
	prefix := "- " + date + " · manual"
	if i := n.findSessionLine(func(line string) bool {
		return line == prefix || strings.HasPrefix(line, prefix+" · ")
	}); i >= 0 {
		n.body[i] = strings.TrimRight(n.body[i], " ") + " · " + joined
		n.parseBody()
		return
	}
	n.insertSessionLine(prefix + " · " + joined)
}

// findSessionLine returns the body index of the first line of "## Sesiones"
// that matches, or -1.
func (n *Note) findSessionLine(match func(string) bool) int {
	if n.sessionsAt < 0 {
		return -1
	}
	for i := n.sessionsAt + 1; i < n.sessionsEnd; i++ {
		if match(n.body[i]) {
			return i
		}
	}
	return -1
}

// insertSessionLine adds line at the top of "## Sesiones", creating the
// section at the end of the note if it is missing.
func (n *Note) insertSessionLine(line string) {
	if n.sessionsAt >= 0 {
		at := n.sessionsAt + 1
		n.body = append(n.body[:at], append([]string{line}, n.body[at:]...)...)
		n.parseBody()
		return
	}
	for len(n.body) > 0 && n.body[len(n.body)-1] == "" {
		n.body = n.body[:len(n.body)-1]
	}
	n.body = append(n.body, "", "## Sesiones", line, "")
	n.parseBody()
}
