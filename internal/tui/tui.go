// Package tui is the terminal UI of "learn tui" (F3): the "Tablero de
// salidas" board of the canvas (Salidas, próximos deseos, sellos de la
// semana, detalle del curso, barra de atajos) with list tabs and the actions
// of the CLI. Every action re-reads the note from disk before writing it, so
// changes made meanwhile by the extension are not lost; "r" reloads.
package tui

import (
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/fdbiondi/learning-tracker/internal/core"
	"github.com/fdbiondi/learning-tracker/internal/importer"
	"github.com/fdbiondi/learning-tracker/internal/importer/youtube"
)

// Options configures the model.
type Options struct {
	Store     core.Store
	VaultPath string
	Now       func() time.Time
	Fetch     importer.Func
	Failed    importer.FailLog   // failed imports ("" path = not recorded)
	Open      func(string) error // opens a URL (xdg-open)
}

// XDGOpen opens a URL with xdg-open without waiting for it.
func XDGOpen(u string) error {
	cmd := exec.Command("xdg-open", u)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

// Tabs (list shown in the left panel).
const (
	tabSalidas = iota
	tabWish
	tabCatalog
	tabDone
	tabDropped
)

var tabNames = []string{"En curso", "Mis deseos", "Catálogo", "Terminados", "Abandonados"}

var tabStatus = []string{"in-progress", "wishlist", "catalog", "done", "dropped"}

const (
	focusList = iota
	focusLessons
)

const (
	promptNone = iota
	promptSearch
	promptPosition
	promptAdd
	promptRemove
)

// Model is the bubbletea model.
type Model struct {
	o Options

	notes []*core.Note
	st    core.Stats
	stale map[*core.Note]int // idle days of the "quieto" courses
	warn  string

	tab    int
	sel    int // index in list()
	lesson int // index in the selected course's lessons
	focus  int
	filter string

	prompt int
	input  textinput.Model

	removeSlug, removeTitle string // course pending confirmation (promptRemove)

	msg    string
	msgErr bool
	busy   bool

	spin    spinner.Model
	stage   importer.Stage // current stage of the import in progress (0 = none)
	label   string
	stageCh <-chan importer.Stage

	w, h int
}

type tickMsg time.Time

// stageMsg reports the stage of the import in progress.
type stageMsg struct{ stage importer.Stage }

// waitStage waits for the next stage; nothing once ch is closed.
func waitStage(ch <-chan importer.Stage) tea.Cmd {
	return func() tea.Msg {
		if s, ok := <-ch; ok {
			return stageMsg{s}
		}
		return nil
	}
}

type addedMsg struct {
	text string
	slug string
	err  error
}

// New loads the courses and builds the model.
func New(o Options) *Model {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Open == nil {
		o.Open = XDGOpen
	}
	if o.Fetch == nil {
		o.Fetch = importer.New(youtube.Fetcher{})
	}
	in := textinput.New()
	in.CharLimit = 300
	m := &Model{o: o, input: in, spin: spinner.New(spinner.WithSpinner(spinner.MiniDot)), w: 110, h: 34}
	m.reload("")
	m.resetLesson()
	return m
}

// Init starts the clock.
func (m *Model) Init() tea.Cmd { return tick() }

func tick() tea.Cmd {
	return tea.Tick(time.Minute, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// reload re-reads every note and keeps the selection on slug (or the current
// selection if slug is empty).
func (m *Model) reload(slug string) {
	if slug == "" {
		if n := m.selected(); n != nil {
			slug = n.Slug()
		}
	}
	notes, errs := m.o.Store.List()
	m.notes = notes
	m.warn = ""
	if len(errs) > 0 {
		m.warn = fmt.Sprintf("aviso: %d notas no se pudieron leer (%v)", len(errs), errs[0])
	}
	m.st = core.ComputeStats(notes, m.o.Now())
	m.stale = map[*core.Note]int{}
	for _, s := range core.Stale(notes, m.o.Now()) {
		m.stale[s.Note] = s.Days
	}
	m.sel = 0
	if slug != "" {
		for i, n := range m.list() {
			if n.Slug() == slug {
				m.sel = i
			}
		}
	}
	m.clampLesson()
}

// list returns the courses of the current tab, filtered.
func (m *Model) list() []*core.Note {
	var out []*core.Note
	switch m.tab {
	case tabSalidas:
		out = m.st.Salidas
	case tabWish:
		out = core.Wishlist(m.notes)
	default:
		for _, n := range m.notes {
			if n.Status() == tabStatus[m.tab] {
				out = append(out, n)
			}
		}
		sort.SliceStable(out, func(i, j int) bool {
			return strings.ToLower(out[i].Title()) < strings.ToLower(out[j].Title())
		})
	}
	if m.filter == "" {
		return out
	}
	f := strings.ToLower(m.filter)
	var kept []*core.Note
	for _, n := range out {
		if strings.Contains(strings.ToLower(n.Title()), f) || strings.Contains(n.Slug(), f) {
			kept = append(kept, n)
		}
	}
	return kept
}

func (m *Model) selected() *core.Note {
	l := m.list()
	if m.sel < 0 || m.sel >= len(l) {
		return nil
	}
	return l[m.sel]
}

func (m *Model) selectedLesson() *core.Lesson {
	n := m.selected()
	if n == nil {
		return nil
	}
	ls := n.Lessons()
	if m.lesson < 0 || m.lesson >= len(ls) {
		return nil
	}
	return ls[m.lesson]
}

// resetLesson puts the lesson cursor on the current lesson.
func (m *Model) resetLesson() {
	m.lesson = 0
	n := m.selected()
	if n == nil {
		return
	}
	if c := n.Summarize().Current; c != nil {
		for i, l := range n.Lessons() {
			if l == c {
				m.lesson = i
			}
		}
	}
}

func (m *Model) clampLesson() {
	n := m.selected()
	if n == nil {
		m.lesson = 0
		return
	}
	m.lesson = min(max(m.lesson, 0), max(len(n.Lessons())-1, 0))
}

func (m *Model) setMsg(err error, format string, a ...any) {
	if err != nil {
		m.msg, m.msgErr = "error: "+err.Error(), true
		return
	}
	m.msg, m.msgErr = fmt.Sprintf(format, a...), false
}

// Update handles messages.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil
	case tickMsg:
		return m, tick()
	case stageMsg:
		if !m.busy {
			return m, nil
		}
		m.stage = msg.stage
		return m, waitStage(m.stageCh)
	case spinner.TickMsg:
		if !m.busy {
			return m, nil
		}
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	case addedMsg:
		m.busy = false
		m.stage = 0
		if msg.err == nil {
			m.tab, m.filter = tabCatalog, ""
			m.reload(msg.slug)
			m.resetLesson()
		}
		m.setMsg(msg.err, "%s", msg.text)
		return m, nil
	case tea.KeyMsg:
		if m.prompt != promptNone {
			return m.updatePrompt(msg)
		}
		return m.updateKey(msg)
	}
	return m, nil
}

func (m *Model) startPrompt(kind int, placeholder string) tea.Cmd {
	m.prompt = kind
	m.input.SetValue("")
	if kind == promptSearch {
		m.input.SetValue(m.filter)
	}
	m.input.Placeholder = placeholder
	m.input.Prompt = map[int]string{promptSearch: "/ ", promptPosition: "minuto: ", promptAdd: "URL: "}[kind]
	return m.input.Focus()
}

func (m *Model) updatePrompt(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	kind := m.prompt
	if kind == promptRemove {
		m.prompt = promptNone
		if msg.String() == "s" || msg.String() == "S" {
			m.remove()
		} else {
			m.setMsg(nil, "cancelado")
		}
		return m, nil
	}
	switch msg.Type {
	case tea.KeyEsc:
		m.prompt = promptNone
		m.input.Blur()
		if kind == promptSearch {
			m.filter = ""
			m.sel = 0
			m.resetLesson()
		}
		return m, nil
	case tea.KeyEnter:
		m.prompt = promptNone
		m.input.Blur()
		val := strings.TrimSpace(m.input.Value())
		switch kind {
		case promptSearch:
			// The filter is already applied while typing.
		case promptPosition:
			if val != "" {
				m.mark(core.MarkOptions{At: val})
			}
		case promptAdd:
			if val != "" {
				return m, m.add(val)
			}
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if kind == promptSearch {
		m.filter = m.input.Value()
		m.sel = 0
		m.resetLesson()
	}
	return m, cmd
}

func (m *Model) updateKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "1", "2", "3", "4", "5":
		m.tab = int(key[0] - '1')
		m.sel, m.focus = 0, focusList
		m.resetLesson()
	case "tab":
		m.focus = 1 - m.focus
	case "left", "h":
		m.focus = focusList
	case "right", "l":
		m.focus = focusLessons
	case "down", "j":
		m.move(1)
	case "up", "k":
		m.move(-1)
	case "pgdown":
		m.move(10)
	case "pgup":
		m.move(-10)
	case "esc":
		if m.filter != "" {
			m.filter, m.sel = "", 0
			m.resetLesson()
		}
	case "/":
		return m, m.startPrompt(promptSearch, "buscar curso")
	case "r":
		m.reload("")
		m.clampLesson()
		m.setMsg(nil, "recargado")
	case "enter":
		m.resume()
	case "o":
		m.openObsidian()
	case "a":
		if m.busy {
			return m, nil
		}
		return m, m.startPrompt(promptAdd, "https://master.dev/courses/…")
	case "m":
		m.mark(core.MarkOptions{To: true})
	case "x":
		m.mark(core.MarkOptions{})
	case "u":
		m.mark(core.MarkOptions{Undo: true})
	case "p":
		if m.selectedLesson() == nil {
			m.setMsg(fmt.Errorf("el curso no tiene lecciones"), "")
			return m, nil
		}
		return m, m.startPrompt(promptPosition, "9:15 o -3:45")
	case "d":
		m.setStatus("wishlist", 0)
	case "D":
		m.askRemove()
	case "s":
		m.setStatus("in-progress", 0)
	case "t":
		m.setStatus("done", 0)
	case "b":
		m.setStatus("dropped", 0)
	case "c":
		m.setStatus("catalog", 0)
	case "J", "K":
		m.reorder(map[string]int{"J": 1, "K": -1}[key])
	}
	return m, nil
}

func (m *Model) move(d int) {
	if m.focus == focusList {
		n := len(m.list())
		if n == 0 {
			return
		}
		old := m.sel
		m.sel = min(max(m.sel+d, 0), n-1)
		if m.sel != old {
			m.resetLesson()
		}
		return
	}
	m.lesson += d
	m.clampLesson()
}

// resume opens the lesson under the cursor (lessons panel) or the current
// lesson of the course, or the course page.
func (m *Model) resume() {
	n := m.selected()
	if n == nil {
		return
	}
	u := n.Front.Get("url")
	what := "el curso"
	l := n.Summarize().Current
	if m.focus == focusLessons {
		l = m.selectedLesson()
	}
	if l != nil && l.URL != "" {
		u, what = l.URL, fmt.Sprintf("L%d", l.Num)
	}
	if u == "" {
		m.setMsg(fmt.Errorf("%s no tiene URL", n.Slug()), "")
		return
	}
	err := m.o.Open(u)
	m.setMsg(err, "abriendo %s: %s", what, u)
}

// ObsidianURI returns the obsidian:// URI that opens the note.
func ObsidianURI(vaultPath, notePath string) string {
	rel, err := filepath.Rel(vaultPath, notePath)
	if err != nil {
		rel = notePath
	}
	esc := func(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
	vault := filepath.Base(filepath.Clean(vaultPath))
	return "obsidian://open?vault=" + esc(vault) + "&file=" + esc(strings.TrimSuffix(filepath.ToSlash(rel), ".md"))
}

func (m *Model) openObsidian() {
	n := m.selected()
	if n == nil {
		return
	}
	err := m.o.Open(ObsidianURI(m.o.VaultPath, n.Path))
	m.setMsg(err, "abriendo %s en Obsidian", n.Slug())
}

// write re-reads the notes from disk, applies f to the selected course, then
// recalculates and writes the notes f returns.
func (m *Model) write(f func(n *core.Note, all []*core.Note) ([]*core.Note, string, error)) {
	sel := m.selected()
	if sel == nil {
		return
	}
	slug := sel.Slug()
	all, _ := m.o.Store.List()
	var n *core.Note
	for _, x := range all {
		if x.Slug() == slug {
			n = x
		}
	}
	if n == nil {
		m.setMsg(fmt.Errorf("no se encontró %s en el disco", slug), "")
		m.reload("")
		return
	}
	changed, text, err := f(n, all)
	if err == nil {
		for _, c := range changed {
			if _, err = c.Recalc(); err != nil {
				break
			}
			if err = core.Write(c); err != nil {
				break
			}
		}
	}
	lesson := m.lesson
	m.reload(slug)
	m.lesson = lesson
	m.clampLesson()
	m.setMsg(err, "%s · %s", slug, text)
}

func (m *Model) today() string { return m.o.Now().Format("2006-01-02") }

func (m *Model) mark(o core.MarkOptions) {
	l := m.selectedLesson()
	if l == nil {
		m.setMsg(fmt.Errorf("el curso no tiene lecciones"), "")
		return
	}
	o.Lesson, o.Date = l.Num, m.today()
	m.write(func(n *core.Note, _ []*core.Note) ([]*core.Note, string, error) {
		items, err := n.Mark(o)
		if err != nil {
			return nil, "", err
		}
		n.AddSessionItems(o.Date, items)
		text := strings.Join(items, " · ")
		if o.Undo {
			text = fmt.Sprintf("L%d → pendiente", o.Lesson)
		} else if text == "" {
			text = "sin cambios"
		}
		return []*core.Note{n}, text, nil
	})
}

func (m *Model) setStatus(status string, pos int) {
	m.write(func(n *core.Note, all []*core.Note) ([]*core.Note, string, error) {
		changed, err := core.SetStatus(all, n, status, pos, m.today())
		label := tabNames[indexOf(tabStatus, status)]
		if err == nil && len(changed) == 0 {
			return nil, "ya está en " + label, nil
		}
		return changed, "→ " + label, err
	})
}

// askRemove opens the confirmation to remove the selected course, or shows
// why it cannot be removed.
func (m *Model) askRemove() {
	n := m.selected()
	if n == nil {
		return
	}
	if err := core.CanRemove(n); err != nil {
		m.setMsg(err, "")
		return
	}
	m.removeSlug, m.removeTitle = n.Slug(), n.Title()
	m.prompt = promptRemove
}

// remove re-reads the course from disk and moves it to Obsidian's trash.
func (m *Model) remove() {
	slug := m.removeSlug
	all, _ := m.o.Store.List()
	var n *core.Note
	for _, x := range all {
		if x.Slug() == slug {
			n = x
		}
	}
	if n == nil {
		m.setMsg(fmt.Errorf("no se encontró %s en el disco", slug), "")
		m.reload("")
		return
	}
	_, err := core.Remove(n, core.TrashPath(m.o.VaultPath))
	m.reload("")
	m.clampLesson()
	m.setMsg(err, "quitado: %s (papelera de Obsidian)", slug)
}

func (m *Model) reorder(d int) {
	n := m.selected()
	if n == nil || n.Status() != "wishlist" {
		m.setMsg(fmt.Errorf("J/K reordena Mis deseos"), "")
		return
	}
	pos := n.Priority() + d
	if pos < 1 || pos > len(core.Wishlist(m.notes)) {
		return
	}
	m.write(func(n *core.Note, all []*core.Note) ([]*core.Note, string, error) {
		changed, err := core.SetStatus(all, n, "wishlist", pos, m.today())
		return changed, fmt.Sprintf("deseo %d", pos), err
	})
	if m.tab == tabWish && m.filter == "" {
		m.sel = pos - 1
	}
}

func (m *Model) add(raw string) tea.Cmd {
	_, label, err := importer.Check(raw)
	if err != nil {
		m.setMsg(m.o.Failed.Track(raw, err, m.o.Now()), "")
		return nil
	}
	m.busy = true
	m.setMsg(nil, "importando %s…", label)
	fetch, today, dir, failed, now := m.o.Fetch, m.today(), m.o.Store.Dir, m.o.Failed, m.o.Now
	m.label = label
	ch := make(chan importer.Stage, 4)
	m.stageCh = ch
	// Never block the import on a slow UI: drop the stage if the buffer is full.
	p := func(s importer.Stage) {
		select {
		case ch <- s:
		default:
		}
	}
	work := func() tea.Msg {
		defer close(ch)
		n, res, err := importer.Prepare(dir, raw, "", today, fetch, p)
		if err == nil {
			err = importer.Save(n, p)
		}
		if err = failed.Track(raw, err, now()); err != nil {
			return addedMsg{err: err}
		}
		return addedMsg{text: AddedText(n, res), slug: n.Slug()}
	}
	return tea.Batch(work, waitStage(ch), m.spin.Tick)
}

// AddedText is the status message after importing a course.
func AddedText(n *core.Note, res *core.Imported) string {
	s := n.Summarize()
	text := fmt.Sprintf("importado %s · %d capítulos · %d lecciones · %s", n.Slug(), s.Chapters, s.Lessons, core.FormatShort(s.Total))
	if res.NoLessons {
		text += " (landing sin lecciones: completar desde la extensión)"
	}
	if res.Warning != "" {
		text += " (" + res.Warning + ")"
	}
	return text
}

func indexOf(list []string, s string) int {
	for i, v := range list {
		if v == s {
			return i
		}
	}
	return 0
}
