package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"github.com/fdbiondi/learning-tracker/internal/core"
)

// Colors of the canvas TUI (docs/design/canvas/TUI.dc.html).
var (
	cBoard     = lipgloss.Color("#14181c")
	cYellow    = lipgloss.Color("#ffd200")
	cRed       = lipgloss.Color("#e2231a")
	cText      = lipgloss.Color("#d4d9db")
	cBright    = lipgloss.Color("#f4f4f1")
	cSecondary = lipgloss.Color("#a9b1b5")
	cDone      = lipgloss.Color("#6b7378")
	cRule      = lipgloss.Color("#3a4247")
	cPending   = lipgloss.Color("#4a5358")

	sText      = lipgloss.NewStyle().Foreground(cText)
	sBright    = lipgloss.NewStyle().Foreground(cBright)
	sTitle     = lipgloss.NewStyle().Foreground(cBright).Bold(true)
	sSecondary = lipgloss.NewStyle().Foreground(cSecondary)
	sDone      = lipgloss.NewStyle().Foreground(cDone)
	sYellow    = lipgloss.NewStyle().Foreground(cYellow)
	sYellowB   = lipgloss.NewStyle().Foreground(cYellow).Bold(true)
	sPending   = lipgloss.NewStyle().Foreground(cPending)
	sSelected  = lipgloss.NewStyle().Background(cYellow).Foreground(cBoard).Bold(true)
	sBrand     = lipgloss.NewStyle().Background(cRed).Foreground(cBoard).Bold(true).Padding(0, 1)
	sTab       = lipgloss.NewStyle().Background(cYellow).Foreground(cBoard).Bold(true).Padding(0, 1)
	sPanel     = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(cRule).Padding(0, 1)
)

const leftWidth = 42 // inner width of the left panel

// fit truncates s to w cells (with "…") and pads it with spaces.
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	s = runewidth.Truncate(s, w, "…")
	return s + strings.Repeat(" ", w-runewidth.StringWidth(s))
}

// minRemoveTitle is the minimum title width (including "…") in the remove prompt.
const minRemoveTitle = 8

// removePrompt builds the remove confirmation so the keys are always visible:
// it truncates only the title, then drops the destination, and never exceeds w.
func removePrompt(title string, w int) string {
	const (
		prefix = "¿Quitar «"
		closer = "»?"
		dest   = " va a la papelera de Obsidian"
		keys   = " · s confirma · cualquier otra tecla cancela"
	)
	build := func(withDest bool) (string, int) {
		tail := closer + keys
		if withDest {
			tail = closer + dest + keys
		}
		return tail, w - runewidth.StringWidth(prefix+tail)
	}
	need := min(runewidth.StringWidth(title), minRemoveTitle)
	tail, avail := build(true)
	if avail < need {
		tail, avail = build(false)
	}
	s := prefix + runewidth.Truncate(title, max(avail, 1), "…") + tail
	if runewidth.StringWidth(s) > w {
		s = runewidth.Truncate(s, max(w, 0), "…")
	}
	return s
}

// right pads s on the left to w cells.
func right(s string, w int) string {
	s = runewidth.Truncate(s, w, "…")
	return strings.Repeat(" ", w-runewidth.StringWidth(s)) + s
}

// rule renders "─ Title ─────".
func rule(title string, w int) string {
	s := "─ " + title + " "
	return sSecondary.Render(s + strings.Repeat("─", max(w-runewidth.StringWidth(s), 0)))
}

// View renders the screen.
func (m *Model) View() string {
	w := max(m.w, 70)
	h := max(m.h, 16)
	keys := m.keyBar(w)
	bodyH := h - 2 - 1 - lipgloss.Height(keys) - 2 // top bar + gap, status, keys, panel borders
	bodyH = max(bodyH, 6)
	lw := min(leftWidth, w/2-4)
	rw := w - lw - 4 - 4 - 1 // borders + padding of both panels, gap

	left := sPanel.Width(lw + 2).Height(bodyH).Render(strings.Join(m.leftLines(lw, bodyH), "\n"))
	rightP := sPanel.Width(rw + 2).Height(bodyH).Render(strings.Join(m.detailLines(rw, bodyH), "\n"))
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, " ", rightP)

	return strings.Join([]string{m.topBar(w), "", body, m.statusLine(w), keys}, "\n")
}

func (m *Model) topBar(w int) string {
	build := func(compact bool) string {
		parts := []string{sBrand.Render("learn")}
		for i, name := range tabNames {
			label := fmt.Sprintf("%d %s", i+1, name)
			if i == m.tab {
				parts = append(parts, sTab.Render(label))
			} else if compact {
				parts = append(parts, sSecondary.Render(fmt.Sprintf(" %d ", i+1)))
			} else {
				parts = append(parts, sSecondary.Render(" "+label+" "))
			}
		}
		return strings.Join(parts, " ")
	}
	tabs := build(false)
	if lipgloss.Width(tabs) > w {
		tabs = build(true) // narrow terminal: only the active tab keeps its name
	}
	now := m.o.Now()
	clock := sSecondary.Render(core.FormatDay(now, true) + " " + now.Format("15:04"))
	gap := w - lipgloss.Width(tabs) - lipgloss.Width(clock)
	if gap < 1 {
		return tabs
	}
	return tabs + strings.Repeat(" ", gap) + clock
}

func (m *Model) statusLine(w int) string {
	switch {
	case m.prompt == promptRemove:
		return sBright.Bold(true).Render(fit(removePrompt(m.removeTitle, w), w))
	case m.prompt != promptNone:
		return m.input.View()
	case m.busy && m.stage != 0:
		return sBright.Render(fit(fmt.Sprintf("%s importando %s · %s…", m.spin.View(), m.label, m.stage), w))
	case m.msg != "":
		st := sBright
		if m.msgErr {
			st = sBright.Bold(true)
		}
		return st.Render(fit(m.msg, w))
	case m.filter != "":
		return sSecondary.Render(fit("filtro: "+m.filter+"  (esc borra)", w))
	case m.warn != "":
		return sSecondary.Render(fit(m.warn, w))
	}
	return ""
}

var keyHelp = [][2]string{
	{"↵", "retomar"}, {"m", "marcar hasta acá"}, {"x", "marcar suelta"}, {"p", "minuto"}, {"u", "deshacer"},
	{"a", "agregar URL"}, {"d", "a deseos"}, {"D", "quitar (Catálogo, sin empezar)"}, {"J/K", "reordenar"}, {"s/t/b/c", "en curso/terminado/abandonar/catálogo"},
	{"/", "buscar"}, {"o", "abrir en Obsidian"}, {"tab", "lecciones"}, {"r", "recargar"}, {"q", "salir"},
}

// keyBar renders the shortcuts, wrapped to the width.
func (m *Model) keyBar(w int) string {
	var lines []string
	cur, curW := "", 0
	for _, k := range keyHelp {
		item := sYellowB.Render(k[0]) + " " + sSecondary.Render(k[1])
		iw := runewidth.StringWidth(k[0]) + 1 + runewidth.StringWidth(k[1])
		if curW > 0 && curW+3+iw > w {
			lines = append(lines, cur)
			cur, curW = "", 0
		}
		if curW > 0 {
			cur += "   "
			curW += 3
		}
		cur += item
		curW += iw
	}
	lines = append(lines, cur)
	return strings.Join(lines, "\n")
}

// arrival renders the estimated arrival ("18 dic", or "–").
func (m *Model) arrival(n *core.Note) string {
	a, ok := m.st.Arrivals[n]
	if !ok || a.Date.IsZero() {
		return "–"
	}
	return core.FormatArrival(a.Date, m.o.Now(), false)
}

func lessonLabel(s core.Summary) string {
	if c := s.Current; c != nil {
		return fmt.Sprintf("L%d", c.Num)
	}
	if s.Lessons == 0 {
		return "–"
	}
	return "fin"
}

// leftLines renders the left panel: Salidas + próximos deseos + sellos on
// the first tab, the full list on the others.
func (m *Model) leftLines(w, h int) []string {
	list := m.list()
	var lines []string
	selLine := -1
	row := func(i int, n *core.Note, text string) {
		if i == m.sel {
			selLine = len(lines)
			if m.focus == focusList {
				text = sSelected.Render(fit("▶ "+text, w))
			} else {
				text = sYellow.Render(fit("▶ "+text, w))
			}
		} else {
			text = sText.Render(fit("  "+text, w))
		}
		lines = append(lines, text)
	}
	tw := w - 2 - 22
	switch m.tab {
	case tabSalidas:
		lines = append(lines, rule("Salidas", w))
		for i, n := range list {
			s := n.Summarize()
			row(i, n, fmt.Sprintf("%s %-4s %4s %11s", fit(n.Title(), tw), lessonLabel(s), fmt.Sprintf("%d%%", s.Progress), m.arrival(n)))
			if d, ok := m.stale[n]; ok {
				lines = append(lines, sSecondary.Render(fit("    "+core.StaleLabel(d)+" · d a deseos · b abandonar", w)))
			}
		}
		if len(list) == 0 {
			lines = append(lines, sSecondary.Render("  (nada en curso)"))
		}
		lines = append(lines, "", rule("Próximos deseos", w))
		wish := core.Wishlist(m.notes)
		for i, n := range wish[:min(len(wish), 3)] {
			a := m.st.Arrivals[n]
			lines = append(lines, sText.Render(fit(fmt.Sprintf("  %d %s %6s %11s", i+1, fit(n.Title(), w-24), core.FormatShort(a.Remaining), m.arrival(n)), w)))
		}
		if len(wish) == 0 {
			lines = append(lines, sSecondary.Render("  (sin deseos)"))
		}
		lines = append(lines, "", rule("Sellos de la semana", w))
		stamps := m.st.Stamps
		room := h - len(lines) - 2
		for _, s := range stamps[:min(len(stamps), max(room, 0))] {
			d := s.Date
			if t, err := time.Parse("2006-01-02", s.Date); err == nil {
				d = core.FormatDay(t, false)
			}
			items := strings.Join(s.Items, " · ")
			t := ""
			if s.Sec > 0 {
				t = core.FormatShort(s.Sec)
			}
			lines = append(lines, sText.Render(fit(fmt.Sprintf("  %s  %s %s %5s", d, fit(s.Note.Title(), 12), fit(items, w-30), t), w)))
		}
		if len(stamps) == 0 {
			lines = append(lines, sSecondary.Render("  (sin sesiones en 7 días)"))
		}
	default:
		lines = append(lines, rule(fmt.Sprintf("%s (%d)", tabNames[m.tab], len(list)), w))
		for i, n := range list {
			s := n.Summarize()
			var text string
			if m.tab == tabWish {
				p := "–"
				if n.Priority() > 0 {
					p = fmt.Sprint(n.Priority())
				}
				text = fmt.Sprintf("%2s %s %6s %11s", p, fit(n.Title(), w-26), core.FormatShort(m.st.Arrivals[n].Remaining), m.arrival(n))
			} else {
				text = fmt.Sprintf("%s %4s %6s", fit(n.Title(), w-16), fmt.Sprintf("%d%%", s.Progress), core.FormatShort(s.Total))
			}
			row(i, n, text)
		}
		if len(list) == 0 {
			lines = append(lines, sSecondary.Render("  (vacío)"))
		}
	}
	// Scroll the list so the selected row stays visible.
	foot := sSecondary.Render(fit(fmt.Sprintf("  ritmo 4 sem: %s/sem · 7 días: %s", core.FormatShort(m.st.Pace), core.FormatShort(m.st.Week)), w))
	room := h - 1
	if len(lines) > room {
		start := 0
		if selLine >= room {
			start = selLine - room + 1
		}
		lines = lines[start : start+room]
	}
	for len(lines) < room {
		lines = append(lines, "")
	}
	return append(lines, foot)
}

// detailLines renders the course detail: header, next stop, stop-line and
// lessons by chapter.
func (m *Model) detailLines(w, h int) []string {
	n := m.selected()
	if n == nil {
		return []string{sSecondary.Render("Sin curso seleccionado.")}
	}
	s := n.Summarize()
	meta := strings.Trim(strings.Join([]string{n.Front.Get("source"), n.Front.Get("teacher")}, " · "), " ·")
	var head []string
	if d, ok := m.stale[n]; ok {
		head = append(head, sYellow.Render(fit(core.StaleLabel(d)+" — ↵ retomar · d a Mis deseos · b a Abandonados", w)))
	}
	head = append(head, []string{
		sTitle.Render(runewidth.Truncate(n.Title(), w, "…")) + "  " + sSecondary.Render(runewidth.Truncate(meta, max(w-runewidth.StringWidth(n.Title())-2, 0), "…")),
		sSecondary.Render(fit(n.Front.Get("url"), w)),
		"",
		sText.Render("Próxima parada  ") + sYellowB.Render(runewidth.Truncate(nextStop(s), max(w-16, 0), "…")),
		"",
		stationLine(n, s, w),
	}...)
	info := fmt.Sprintf("%s de %s · %d/%d lecciones", core.FormatShort(s.Watched), core.FormatShort(s.Total), s.DoneLessons, s.Lessons)
	if a := m.arrival(n); a != "–" {
		info += " · llegada " + core.FormatArrival(m.st.Arrivals[n].Date, m.o.Now(), true)
	}
	head = append(head, sSecondary.Render(fit(info, w)), "")

	var body []string
	cursor := -1
	ls := n.Lessons()
	idx := map[*core.Lesson]int{}
	for i, l := range ls {
		idx[l] = i
	}
	for _, c := range n.Chapters {
		dur := 0
		for _, l := range c.Lessons {
			dur += max(l.Dur, 0)
		}
		if len(c.Lessons) == 0 {
			dur = max(c.Dur, 0)
		}
		body = append(body, sSecondary.Render(fit("  "+fit(c.Title, w-8)+right(core.FormatShort(dur), 6), w)))
		for _, l := range c.Lessons {
			if idx[l] == m.lesson {
				cursor = len(body)
			}
			body = append(body, m.lessonLine(l, s.Current, idx[l] == m.lesson, w))
		}
	}
	if len(ls) == 0 {
		body = append(body, sSecondary.Render(fit("  (sin lecciones: completar desde la extensión)", w)))
	}
	room := max(h-len(head), 1)
	if len(body) > room {
		start := 0
		if cursor >= 0 {
			start = min(max(cursor-room/2, 0), len(body)-room)
		}
		body = body[start : start+room]
	}
	return append(head, body...)
}

func nextStop(s core.Summary) string {
	c := s.Current
	switch {
	case c == nil && s.Lessons == 0:
		return "sin lecciones"
	case c == nil:
		return "terminado"
	case c.State == core.Started && c.Pos >= 0 && s.LessonLeft >= 0:
		return fmt.Sprintf("L%d %s · desde %s (faltan %s)", c.Num, c.Title, core.FormatDuration(c.Pos), core.FormatDuration(s.LessonLeft))
	case c.State == core.Started && c.Pos >= 0:
		return fmt.Sprintf("L%d %s · desde %s", c.Num, c.Title, core.FormatDuration(c.Pos))
	}
	return fmt.Sprintf("L%d %s · desde el principio", c.Num, c.Title)
}

func (m *Model) lessonLine(l, current *core.Lesson, isCursor bool, w int) string {
	glyph, st := "·", sText
	switch {
	case l == current:
		glyph, st = "●", sYellow
	case l.State == core.Watched:
		glyph, st = "✓", sDone
	case l.State == core.Started:
		glyph = "◐"
	}
	dur := "–"
	if l.Dur >= 0 {
		dur = core.FormatShort(l.Dur)
	}
	tail := right(dur, 6)
	if l.State == core.Started && l.Pos >= 0 {
		tail = core.FormatDuration(l.Pos) + " / " + right(dur, 6)
	}
	prefix := "  "
	if isCursor {
		prefix = "› "
	}
	tw := max(w-7-runewidth.StringWidth(tail), 4)
	text := fmt.Sprintf("%s%s %02d %s%s", prefix, glyph, l.Num, fit(l.Title, tw), tail)
	if isCursor && m.focus == focusLessons {
		return sSelected.Render(fit(text, w))
	}
	return st.Render(fit(text, w))
}

// stationLine is the stop-line: each lesson is a stretch as long as its
// duration; watched in white, the current lesson's progress in yellow with
// "●" at the position, pending in grey.
func stationLine(n *core.Note, s core.Summary, w int) string {
	if s.Total <= 0 || w <= 0 {
		return sPending.Render(strings.Repeat("─", max(w, 0)))
	}
	type span struct {
		from, to, seen int
		cur            bool
	}
	var spans []span
	t := 0
	for _, l := range n.Lessons() {
		d := max(l.Dur, 0)
		sp := span{from: t, to: t + d, cur: l == s.Current}
		switch {
		case l.State == core.Watched:
			sp.seen = d
		case l.State == core.Started && l.Pos > 0:
			sp.seen = min(l.Pos, d)
		}
		spans = append(spans, sp)
		t += d
	}
	dot := -1
	if c := s.Current; c != nil {
		for _, sp := range spans {
			if sp.cur {
				dot = min(sp.from+sp.seen, s.Total) * (w - 1) / s.Total
			}
		}
	}
	var b strings.Builder
	k := 0
	for i := 0; i < w; i++ {
		at := (2*i + 1) * s.Total / (2 * w) // middle of the cell
		for k < len(spans)-1 && at >= spans[k].to {
			k++
		}
		switch {
		case i == dot:
			b.WriteString(sYellowB.Render("●"))
		case len(spans) > 0 && at < spans[k].from+spans[k].seen && spans[k].cur:
			b.WriteString(sYellowB.Render("━"))
		case len(spans) > 0 && at < spans[k].from+spans[k].seen:
			b.WriteString(sBright.Render("━"))
		default:
			b.WriteString(sPending.Render("─"))
		}
	}
	return b.String()
}
