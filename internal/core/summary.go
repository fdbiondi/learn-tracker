package core

import "strconv"

// Summary holds the values computed from the body.
type Summary struct {
	Chapters    int
	Lessons     int
	DoneLessons int
	Total       int // seconds
	Watched     int // seconds (watched lessons + partial position)
	Remaining   int // seconds
	Progress    int // % by time
	Current     *Lesson
	LessonLeft  int // seconds; -1 if unknown
	ChapterLeft int // seconds left in the current lesson's chapter; -1 if no current
	LastSession string
}

// Summarize computes the summary of a note.
//
// Rules (2b): duration of a chapter = sum of its lessons, or the heading
// duration when it has no lessons. Progress is by time. The current lesson is
// the last [/] lesson; if there is none, the first pending lesson after the
// last watched one.
func (n *Note) Summarize() Summary {
	s := Summary{Chapters: len(n.Chapters), LessonLeft: -1, ChapterLeft: -1}
	for _, c := range n.Chapters {
		s.Total += chapterTotal(c)
		for _, l := range c.Lessons {
			s.Lessons++
			s.Watched += watched(l)
			if l.State == Watched {
				s.DoneLessons++
			}
		}
	}
	s.Remaining = max(s.Total-s.Watched, 0)
	if s.Total > 0 {
		s.Progress = roundDiv(s.Watched*100, s.Total)
	}
	s.Current = n.currentLesson()
	if c := s.Current; c != nil {
		if c.Dur >= 0 {
			s.LessonLeft = c.Dur - max(c.Pos, 0)
		}
		s.ChapterLeft = 0
		for _, l := range c.Chap.Lessons {
			if l.Dur > 0 {
				s.ChapterLeft += l.Dur - watched(l)
			}
		}
	}
	s.LastSession = n.LastSessionDate()
	return s
}

func chapterTotal(c *Chapter) int {
	if len(c.Lessons) == 0 {
		return max(c.Dur, 0)
	}
	t := 0
	for _, l := range c.Lessons {
		t += max(l.Dur, 0)
	}
	return t
}

func watched(l *Lesson) int {
	switch {
	case l.Dur < 0:
		return 0
	case l.State == Watched:
		return l.Dur
	case l.State == Started && l.Pos > 0:
		return min(l.Pos, l.Dur)
	}
	return 0
}

func (n *Note) currentLesson() *Lesson {
	all := n.Lessons()
	var started *Lesson
	lastWatched := -1
	for i, l := range all {
		if l.State == Started {
			started = l
		}
		if l.State == Watched {
			lastWatched = i
		}
	}
	if started != nil {
		return started
	}
	for _, l := range all[lastWatched+1:] {
		if l.State == Pending {
			return l
		}
	}
	return nil
}

// Recalc rewrites the computed summary in the frontmatter. It returns whether
// the note changed.
func (n *Note) Recalc() (bool, error) {
	s := n.Summarize()
	type kv struct {
		key, val string
		kind     int
	}
	vals := []kv{
		{"chapters", strconv.Itoa(s.Chapters), Plain},
		{"lessons", strconv.Itoa(s.Lessons), Plain},
		{"done_lessons", strconv.Itoa(s.DoneLessons), Plain},
		{"duration_min", strconv.Itoa(roundDiv(s.Total, 60)), Plain},
		{"remaining_min", strconv.Itoa(roundDiv(s.Remaining, 60)), Plain},
		{"progress", strconv.Itoa(s.Progress), Plain},
		{"current_lesson", "", Plain},
		{"position", "", Quoted},
		{"lesson_left", "", Quoted},
	}
	if c := s.Current; c != nil {
		vals[6].val = strconv.Itoa(c.Num)
		if c.State == Started && c.Pos >= 0 {
			vals[7].val = FormatDuration(c.Pos)
			if s.LessonLeft >= 0 {
				vals[8].val = FormatDuration(s.LessonLeft)
			}
		}
	}
	if s.LastSession != "" {
		vals = append(vals, kv{"last_session", s.LastSession, Plain})
	}
	changed := false
	for _, v := range vals {
		c, err := n.Front.Set(v.key, v.val, v.kind)
		if err != nil {
			return changed, err
		}
		changed = changed || c
	}
	return changed, nil
}
