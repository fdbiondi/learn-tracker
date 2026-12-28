package core

import (
	"fmt"
	"strings"
)

// CourseInfo is the imported structure of a course.
type CourseInfo struct {
	Slug     string
	Source   string
	URL      string
	Title    string
	Teacher  string
	Cover    string
	Tags     []string
	Chapters []ChapterInfo
}

// ChapterInfo is an imported chapter. Dur < 0 = unknown.
type ChapterInfo struct {
	Title   string
	Dur     int
	Lessons []LessonInfo
}

// LessonInfo is an imported lesson.
type LessonInfo struct {
	Title string
	URL   string
	Dur   int
}

// NewNote builds a note in format 2b from imported info, with status
// "catalog" and added = date. The summary is already computed.
func NewNote(ci CourseInfo, date string) (*Note, error) {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	opt := func(key, v string, kind int) {
		if v == "" {
			w("%s:\n", key)
		} else {
			w("%s: %s\n", key, renderScalar(v, kind))
		}
	}
	tags := make([]string, len(ci.Tags))
	for i, t := range ci.Tags {
		tags[i] = quoteIfNeeded(t)
	}
	w("---\n")
	w("type: course\n")
	opt("source", ci.Source, Plain)
	opt("url", ci.URL, Plain)
	opt("title", ci.Title, Quoted)
	w("aliases: [%s]\n", quote(ci.Title))
	opt("teacher", ci.Teacher, Plain)
	opt("cover", ci.Cover, Plain)
	w("status: catalog\n")
	w("priority:\n")
	w("tags: [%s]\n", strings.Join(tags, ", "))
	w("added: %s\n", date)
	w("started:\nfinished:\n")
	w("# ── resumen calculado por la app (no editar a mano) ──\n")
	for _, k := range []string{"chapters", "lessons", "done_lessons", "duration_min", "remaining_min", "progress", "current_lesson", "position", "lesson_left", "last_session"} {
		w("%s:\n", k)
	}
	w("---\n")
	for _, line := range renderChapters(ci.Chapters) {
		w("%s\n", line)
	}
	w("\n## Sesiones\n")
	n, err := ParseNote([]byte(b.String()))
	if err != nil {
		return nil, fmt.Errorf("nota generada inválida: %w", err)
	}
	if _, err := n.Recalc(); err != nil {
		return nil, err
	}
	return n, nil
}

// quoteIfNeeded keeps plain tags plain (devops) and quotes anything else.
func quoteIfNeeded(s string) string {
	for _, r := range s {
		if !(r == '-' || r == '_' || r == '/' || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')) {
			return quote(s)
		}
	}
	return s
}

// renderChapters renders chapters and their (pending) lessons, numbered from
// 1; each chapter is preceded by a blank line.
func renderChapters(chapters []ChapterInfo) []string {
	var out []string
	num := 0
	for i, c := range chapters {
		h := fmt.Sprintf("## %d · %s", i+1, c.Title)
		if c.Dur >= 0 {
			h += " · " + FormatDuration(c.Dur)
		}
		out = append(out, "", h)
		for _, l := range c.Lessons {
			num++
			lesson := Lesson{Num: num, Title: l.Title, URL: l.URL, Dur: l.Dur, State: Pending, Pos: -1}
			out = append(out, lesson.render())
		}
	}
	return out
}

// HasLessons reports whether the note lists any lesson (landing imports
// have only chapters).
func (n *Note) HasLessons() bool { return len(n.Lessons()) > 0 }

// FillLessons completes a note that has chapters but no lessons (a landing
// import) with the chapters and lessons read from the player. The note keeps
// its chapter titles; durations become the exact ones. The number of
// chapters must match. Frontmatter and other sections are not touched.
func (n *Note) FillLessons(chapters []ChapterInfo) error {
	if n.HasLessons() {
		return fmt.Errorf("la nota ya tiene lecciones")
	}
	if len(n.Chapters) == 0 {
		return fmt.Errorf("la nota no tiene capítulos")
	}
	if len(chapters) != len(n.Chapters) {
		return fmt.Errorf("la nota tiene %d capítulos y el player %d", len(n.Chapters), len(chapters))
	}
	merged := make([]ChapterInfo, len(chapters))
	for i, c := range chapters {
		merged[i] = c
		merged[i].Title = n.Chapters[i].Title
	}
	start := n.Chapters[0].line
	end := len(n.body)
	if n.sessionsAt > start {
		end = n.sessionsAt
	}
	for i := n.Chapters[len(n.Chapters)-1].line + 1; i < end; i++ {
		if reHeading.MatchString(n.body[i]) {
			end = i
			break
		}
	}
	lines := renderChapters(merged)[1:]
	if end < len(n.body) {
		lines = append(lines, "")
	}
	n.flushLessons()
	n.body = append(append(append([]string{}, n.body[:start]...), lines...), n.body[end:]...)
	n.parseBody()
	return nil
}
