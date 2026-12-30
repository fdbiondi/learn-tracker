// Package desktop is the Go side of "learn-desktop" (F4): the "Cartelera
// ancha" main view as data for the web page, and the actions of the TUI.
// It does not import Wails, so it is tested without a window; the Wails
// binding lives in cmd/learn-desktop. Every action re-reads the note from
// disk before writing it, so changes made meanwhile by the extension (or the
// TUI/CLI) are not lost; the page reloads on "r" and when the window gets the
// focus back.
package desktop

import (
	"embed"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/fdbiondi/learning-tracker/internal/core"
	"github.com/fdbiondi/learning-tracker/internal/importer"
	"github.com/fdbiondi/learning-tracker/internal/importer/youtube"
	"github.com/fdbiondi/learning-tracker/internal/tui"
)

// Frontend holds the page (HTML, CSS, JS, fonts) under "frontend/".
//
//go:embed all:frontend
var Frontend embed.FS

// Options configures the App.
type Options struct {
	Store     core.Store
	VaultPath string
	Now       func() time.Time
	Fetch     importer.Func
	Failed    importer.FailLog   // failed imports ("" path = not recorded)
	Open      func(string) error // opens a URL (xdg-open)
}

// App is bound to the page: its exported methods are window.go.desktop.App.*.
type App struct {
	o  Options
	mu sync.Mutex

	// stageMu guards stage; it is not mu because Add reports StageSaving
	// while holding mu.
	stageMu sync.Mutex
	stage   importer.Stage
}

// New builds the App.
func New(o Options) *App {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Open == nil {
		o.Open = tui.XDGOpen
	}
	if o.Fetch == nil {
		o.Fetch = importer.New(youtube.Fetcher{})
	}
	return &App{o: o}
}

// Tab ids: "inicio" and the statuses.
var tabs = []struct{ id, label, note string }{
	{"inicio", "Inicio", ""},
	{"in-progress", "En curso", "Los que estás haciendo ahora. ↵ retoma el seleccionado."},
	{"wishlist", "Mis deseos", "Orden de salida: las fechas salen de tu ritmo de las últimas 4 semanas. J / K mueve el seleccionado."},
	{"catalog", "Catálogo", "Todo lo que podrías hacer, sin compromiso. d pasa un curso a Mis deseos. D quita uno que nunca empezaste (va a la papelera de Obsidian)."},
	{"done", "Terminados", "Nada se borra: cada curso guarda sus sesiones."},
	{"dropped", "Abandonados", "Quedan con su avance; se pueden retomar."},
}

// View is everything the page renders.
type View struct {
	Today   string             `json:"today"`
	Pace    string             `json:"pace"` // "5h20" or ""
	Warn    string             `json:"warn"`
	Tabs    []Tab              `json:"tabs"`
	Rows    []Row              `json:"rows"`    // Inicio shelves
	Lists   map[string]List    `json:"lists"`   // by tab id (not "inicio")
	Courses map[string]*Course `json:"courses"` // by slug
}

// Tab is a top bar tab.
type Tab struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Count string `json:"count"`
}

// Row is a shelf of Inicio.
type Row struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Note  string   `json:"note"`
	Slugs []string `json:"slugs"`
}

// List is a list tab: title, explanation and courses in order.
type List struct {
	Title string   `json:"title"`
	Note  string   `json:"note"`
	Slugs []string `json:"slugs"`
}

// Course is one course: its cover, the footer detail, the board and the
// lessons for the panel.
type Course struct {
	Slug     string    `json:"slug"`
	Title    string    `json:"title"`
	Source   string    `json:"source"`
	Teacher  string    `json:"teacher"`
	Cover    string    `json:"cover"`
	Status   string    `json:"status"`
	Rank     int       `json:"rank"`     // wishlist priority
	Progress int       `json:"progress"` // %, bar on in-progress covers
	A        string    `json:"a"`        // cover meta, left
	B        string    `json:"b"`        // cover meta, right (bold)
	Detail   string    `json:"detail"`   // footer
	Stale    string    `json:"stale"`    // "quieto hace N días", in-progress idle 3+ days
	Current  int       `json:"current"`  // current lesson number, 0 = none
	Board    Board     `json:"board"`
	Chapters []Chapter `json:"chapters"`
}

// Board is the "Retomar" board of a course.
type Board struct {
	Meta    string   `json:"meta"`    // teacher · chapters · lessons · total
	Now     string   `json:"now"`     // "L5 Permissions · desde 9:15"
	Arrival string   `json:"arrival"` // "vie 18 dic" or "–"
	Stamp   string   `json:"stamp"`   // last session date (and end time)
	Status  string   `json:"status"`  // last session line
	Left    []Remain `json:"left"`    // Lo que falta
}

// Remain is a row of "Lo que falta".
type Remain struct {
	Label string `json:"label"`
	Text  string `json:"text"`
	Value string `json:"value"`
	Now   bool   `json:"now"` // yellow (the current lesson)
}

// Chapter of the lesson panel and the stop-line.
type Chapter struct {
	Num     int      `json:"num"`
	Title   string   `json:"title"`
	Dur     int      `json:"dur"` // seconds
	Left    string   `json:"left"`
	Lessons []Lesson `json:"lessons"`
}

// Lesson of the lesson panel and the stop-line.
type Lesson struct {
	Num     int    `json:"num"`
	Title   string `json:"title"`
	Dur     int    `json:"dur"` // seconds, 0 if unknown
	DurText string `json:"durText"`
	State   string `json:"state"` // done | started | pending
	Pos     int    `json:"pos"`   // seconds, started only
	PosText string `json:"posText"`
	Date    string `json:"date"`
}

// Result is the outcome of an action.
type Result struct {
	OK   bool   `json:"ok"`
	Msg  string `json:"msg"`
	Slug string `json:"slug"` // course to select afterwards
}

func fail(err error) Result { return Result{Msg: "error: " + err.Error()} }

// State reads every note and builds the view.
func (a *App) State() View {
	a.mu.Lock()
	defer a.mu.Unlock()
	notes, errs := a.o.Store.List()
	return a.build(notes, errs)
}

func (a *App) build(notes []*core.Note, errs []error) View {
	now := a.o.Now()
	st := core.ComputeStats(notes, now)
	v := View{Today: core.FormatDay(now, true), Lists: map[string]List{}, Courses: map[string]*Course{}}
	if st.Pace > 0 {
		v.Pace = core.FormatShort(st.Pace)
	}
	if len(errs) > 0 {
		v.Warn = fmt.Sprintf("aviso: %d notas no se pudieron leer (%v)", len(errs), errs[0])
	}

	byStatus := map[string][]*core.Note{}
	for _, n := range notes {
		byStatus[n.Status()] = append(byStatus[n.Status()], n)
	}
	for _, s := range []string{"catalog", "done", "dropped"} {
		l := byStatus[s]
		sort.SliceStable(l, func(i, j int) bool { return strings.ToLower(l[i].Title()) < strings.ToLower(l[j].Title()) })
	}
	ordered := map[string][]*core.Note{
		"in-progress": st.Salidas,
		"wishlist":    core.Wishlist(notes),
		"catalog":     byStatus["catalog"],
		"done":        byStatus["done"],
		"dropped":     byStatus["dropped"],
	}

	// Departure of each course in the queue (Salidas, then the wishlist) =
	// arrival of the one before it; the first leaves today.
	departs := map[*core.Note]string{}
	prev := "hoy"
	for _, n := range append(append([]*core.Note{}, st.Salidas...), ordered["wishlist"]...) {
		departs[n] = prev
		prev = "–"
		if d := st.Arrivals[n].Date; !d.IsZero() {
			prev = core.FormatArrival(d, now, false)
		}
	}

	for _, t := range tabs {
		tab := Tab{ID: t.id, Label: t.label}
		if t.id != "inicio" {
			tab.Count = fmt.Sprint(len(ordered[t.id]))
			v.Lists[t.id] = List{Title: t.label, Note: t.note, Slugs: slugs(ordered[t.id])}
		}
		v.Tabs = append(v.Tabs, tab)
	}

	stale := map[*core.Note]int{}
	for _, s := range core.Stale(notes, now) {
		stale[s.Note] = s.Days
	}
	for _, n := range notes {
		v.Courses[n.Slug()] = a.course(n, st, departs, now, stale[n])
	}

	// Inicio: En curso, Mis deseos, Catálogo by topic (first tag).
	rem := 0
	for _, n := range st.Salidas {
		rem += st.Arrivals[n].Remaining
	}
	note := fmt.Sprint(len(st.Salidas))
	if len(st.Salidas) > 0 {
		note += " · faltan " + core.FormatShort(rem) + " en total"
	}
	v.Rows = append(v.Rows,
		Row{ID: "in-progress", Title: "En curso", Note: note, Slugs: slugs(st.Salidas)},
		Row{ID: "wishlist", Title: "Mis deseos", Note: "orden de salida · J / K mueve el seleccionado", Slugs: slugs(ordered["wishlist"])},
	)
	v.Rows = append(v.Rows, topicRows(ordered["catalog"])...)
	return v
}

// NoTopic is the shelf of catalog courses without tags.
const NoTopic = "Sin tema"

// topicRows groups the catalog by first tag: biggest topic first, then by
// name; "Sin tema" last.
func topicRows(catalog []*core.Note) []Row {
	groups := map[string][]*core.Note{}
	var names []string
	for _, n := range catalog {
		topic := NoTopic
		if tags := n.Front.GetList("tags"); len(tags) > 0 && strings.TrimSpace(tags[0]) != "" {
			topic = strings.TrimSpace(tags[0])
		}
		if _, ok := groups[topic]; !ok {
			names = append(names, topic)
		}
		groups[topic] = append(groups[topic], n)
	}
	sort.SliceStable(names, func(i, j int) bool {
		a, b := names[i], names[j]
		if (a == NoTopic) != (b == NoTopic) {
			return b == NoTopic
		}
		if len(groups[a]) != len(groups[b]) {
			return len(groups[a]) > len(groups[b])
		}
		return a < b
	})
	var rows []Row
	for _, name := range names {
		rows = append(rows, Row{ID: "topic:" + name, Title: "Catálogo · " + name, Note: fmt.Sprint(len(groups[name])), Slugs: slugs(groups[name])})
	}
	return rows
}

func slugs(notes []*core.Note) []string {
	out := []string{}
	for _, n := range notes {
		out = append(out, n.Slug())
	}
	return out
}

func lessonName(l *core.Lesson) string { return fmt.Sprintf("L%d %s", l.Num, l.Title) }

func join(parts ...string) string {
	var kept []string
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, " · ")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

func (a *App) course(n *core.Note, st core.Stats, departs map[*core.Note]string, now time.Time, staleDays int) *Course {
	s := n.Summarize()
	c := &Course{
		Slug: n.Slug(), Title: n.Title(), Source: n.Front.Get("source"), Teacher: n.Front.Get("teacher"),
		Cover: n.Front.Get("cover"), Status: n.Status(), Rank: n.Priority(), Progress: s.Progress,
	}
	total := core.FormatShort(s.Total)
	arrival := "–"
	if d := st.Arrivals[n].Date; !d.IsZero() {
		arrival = core.FormatArrival(d, now, true)
	}
	cur := "sin lecciones"
	if s.Lessons > 0 {
		cur = "todas vistas"
	}
	if s.Current != nil {
		c.Current = s.Current.Num
		cur = lessonName(s.Current)
	}

	switch c.Status {
	case "in-progress":
		c.A = cur + fmt.Sprintf(" · %d%%", s.Progress)
		c.B = "faltan " + core.FormatShort(s.Remaining)
		parts := []string{c.Teacher}
		if s.LessonLeft >= 0 {
			parts = append(parts, "lección "+core.FormatDuration(s.LessonLeft))
		}
		if s.ChapterLeft >= 0 {
			parts = append(parts, "capítulo "+core.FormatDuration(s.ChapterLeft))
		}
		c.Detail = join(append(parts, "curso "+core.FormatShort(s.Remaining), "llega "+arrival)...)
		if staleDays > 0 {
			c.Stale = core.StaleLabel(staleDays)
			c.Detail = join(c.Stale, "d a Mis deseos", "b a Abandonados", c.Detail)
		}
	case "wishlist":
		c.A = join(c.Teacher, total)
		c.B = "sale " + departs[n]
		c.Detail = join(fmt.Sprintf("deseo nº %d", c.Rank), c.Teacher, total, "sale "+departs[n]+", llega "+arrival)
	case "catalog":
		c.A = join(c.Teacher, total)
		c.Detail = join("catálogo", c.Teacher, plural(s.Lessons, "lección", "lecciones"), total, "d lo pasa a Mis deseos")
	case "done":
		c.A = fmt.Sprintf("%d / %d lecciones", s.DoneLessons, s.Lessons)
		if f := n.Front.Get("finished"); f != "" {
			if t, err := time.Parse("2006-01-02", f); err == nil {
				c.B = core.FormatArrival(t, now, false)
				c.Detail = "terminado el " + c.B
			}
		}
		c.Detail = join(c.Detail, total)
	case "dropped":
		c.A = fmt.Sprintf("%d / %d lecciones", s.DoneLessons, s.Lessons)
		c.B = fmt.Sprintf("%d%%", s.Progress)
		c.Detail = join("abandonado", cur, fmt.Sprintf("%d%% visto", s.Progress), "se puede retomar")
	default:
		c.A = join(c.Teacher, total)
		c.Detail = join("estado "+c.Status, c.Teacher, total)
	}

	// Board.
	b := &c.Board
	b.Meta = join(c.Teacher, plural(s.Chapters, "capítulo", "capítulos"), plural(s.Lessons, "lección", "lecciones"), total)
	b.Arrival = arrival
	switch {
	case s.Current == nil:
		b.Now = cur
	case s.Current.State == core.Started && s.Current.Pos > 0:
		b.Now = lessonName(s.Current) + " · desde " + core.FormatDuration(s.Current.Pos)
	default:
		b.Now = lessonName(s.Current) + " · desde el principio"
	}
	if stamps := n.Stamps(); len(stamps) > 0 {
		last := stamps[0]
		day := "hoy"
		if t, err := time.Parse("2006-01-02", last.Date); err == nil && last.Date != now.Format("2006-01-02") {
			day = core.FormatArrival(t, now, false)
		}
		if last.End != "" {
			day += " " + last.End
		}
		b.Stamp = day
		when := last.Kind
		if last.Start != "" {
			when += " " + last.Start + "–" + last.End
		}
		b.Status = "Último registro (" + day + "): " + join(append([]string{when}, last.Items...)...)
	}
	if s.Current != nil {
		if s.LessonLeft >= 0 {
			b.Left = append(b.Left, Remain{Label: "Lección", Text: "hasta el fin de " + lessonName(s.Current), Value: core.FormatDuration(s.LessonLeft), Now: true})
		}
		pend := 0
		for _, l := range s.Current.Chap.Lessons {
			if l.State != core.Watched {
				pend++
			}
		}
		b.Left = append(b.Left, Remain{Label: "Capítulo", Text: s.Current.Chap.Title + " · " + plural(pend, "lección", "lecciones"), Value: core.FormatDuration(s.ChapterLeft)})
	}
	if s.Total > 0 {
		left := s.Lessons - s.DoneLessons
		b.Left = append(b.Left, Remain{Label: "Curso", Text: fmt.Sprintf("%s · %d%% del tiempo", plural(left, "lección", "lecciones"), 100-s.Progress), Value: core.FormatShort(s.Remaining)})
	}

	// Chapters and lessons.
	for _, ch := range n.Chapters {
		cc := Chapter{Num: ch.Num, Title: ch.Title}
		left := 0
		for _, l := range ch.Lessons {
			ll := Lesson{Num: l.Num, Title: l.Title, Dur: max(l.Dur, 0), State: "pending", Date: l.Date}
			if l.Dur >= 0 {
				ll.DurText = core.FormatDuration(l.Dur)
			}
			switch l.State {
			case core.Watched:
				ll.State = "done"
			case core.Started:
				ll.State = "started"
				if l.Pos > 0 {
					ll.Pos, ll.PosText = l.Pos, core.FormatDuration(l.Pos)
				}
			}
			if ll.State != "done" {
				left += max(ll.Dur-ll.Pos, 0)
			}
			cc.Dur += ll.Dur
			cc.Lessons = append(cc.Lessons, ll)
		}
		if len(ch.Lessons) == 0 {
			cc.Dur = max(ch.Dur, 0)
			left = cc.Dur
		}
		cc.Left = core.FormatShort(left)
		c.Chapters = append(c.Chapters, cc)
	}
	return c
}

// write re-reads the notes from disk, applies f to the course slug, then
// recalculates and writes the notes f returns.
func (a *App) write(slug string, f func(n *core.Note, all []*core.Note) ([]*core.Note, string, error)) Result {
	a.mu.Lock()
	defer a.mu.Unlock()
	all, _ := a.o.Store.List()
	var n *core.Note
	for _, x := range all {
		if x.Slug() == slug {
			n = x
		}
	}
	if n == nil {
		return fail(fmt.Errorf("no se encontró %s en el disco", slug))
	}
	changed, text, err := f(n, all)
	if err != nil {
		return fail(err)
	}
	for _, c := range changed {
		if _, err := c.Recalc(); err != nil {
			return fail(err)
		}
		if err := core.Write(c); err != nil {
			return fail(err)
		}
	}
	return Result{OK: true, Msg: slug + " · " + text, Slug: slug}
}

func (a *App) today() string { return a.o.Now().Format("2006-01-02") }

// Mark marks a lesson of the course: mode "to" (hasta acá), "one" (una
// lección), "at" (minute, 9:15 or -3:45) or "undo". The items go to the
// "manual" line of the day.
func (a *App) Mark(slug string, lesson int, mode, at string) Result {
	o := core.MarkOptions{Lesson: lesson, Date: a.today()}
	switch mode {
	case "to":
		o.To = true
	case "one":
	case "at":
		if strings.TrimSpace(at) == "" {
			return fail(fmt.Errorf("falta el minuto"))
		}
		o.At = strings.TrimSpace(at)
	case "undo":
		o.Undo = true
	default:
		return fail(fmt.Errorf("modo inválido %q", mode))
	}
	return a.write(slug, func(n *core.Note, _ []*core.Note) ([]*core.Note, string, error) {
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

// SetStatus changes the status (wishlist goes last in Mis deseos).
func (a *App) SetStatus(slug, status string) Result {
	label := status
	for _, t := range tabs {
		if t.id == status {
			label = t.label
		}
	}
	return a.write(slug, func(n *core.Note, all []*core.Note) ([]*core.Note, string, error) {
		changed, err := core.SetStatus(all, n, status, 0, a.today())
		if err == nil && len(changed) == 0 {
			return nil, "ya está en " + label, nil
		}
		return changed, "→ " + label, err
	})
}

// findLocked re-reads the notes from disk and returns the course slug; the
// caller holds a.mu.
func (a *App) findLocked(slug string) (*core.Note, error) {
	all, _ := a.o.Store.List()
	for _, x := range all {
		if x.Slug() == slug {
			return x, nil
		}
	}
	return nil, fmt.Errorf("no se encontró %s en el disco", slug)
}

// CanRemove says whether the course can be removed (Catálogo, never started);
// if not, Msg explains why.
func (a *App) CanRemove(slug string) Result {
	a.mu.Lock()
	defer a.mu.Unlock()
	n, err := a.findLocked(slug)
	if err == nil {
		err = core.CanRemove(n)
	}
	if err != nil {
		return fail(err)
	}
	return Result{OK: true, Slug: slug}
}

// Remove moves a never-started Catálogo course to Obsidian's trash.
func (a *App) Remove(slug string) Result {
	a.mu.Lock()
	defer a.mu.Unlock()
	n, err := a.findLocked(slug)
	if err != nil {
		return fail(err)
	}
	if _, err := core.Remove(n, core.TrashPath(a.o.VaultPath)); err != nil {
		return fail(err)
	}
	return Result{OK: true, Msg: slug + " · quitado (papelera de Obsidian)", Slug: slug}
}

// Reorder moves a wish d places (J = +1, K = -1).
func (a *App) Reorder(slug string, d int) Result {
	return a.write(slug, func(n *core.Note, all []*core.Note) ([]*core.Note, string, error) {
		if n.Status() != "wishlist" {
			return nil, "", fmt.Errorf("J/K reordena Mis deseos")
		}
		pos := n.Priority() + d
		if pos < 1 || pos > len(core.Wishlist(all)) {
			return nil, fmt.Sprintf("deseo %d", n.Priority()), nil
		}
		changed, err := core.SetStatus(all, n, "wishlist", pos, a.today())
		return changed, fmt.Sprintf("deseo %d", pos), err
	})
}

func (a *App) find(slug string) (*core.Note, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	all, _ := a.o.Store.List()
	for _, n := range all {
		if n.Slug() == slug {
			return n, nil
		}
	}
	return nil, fmt.Errorf("no se encontró %s en el disco", slug)
}

// Resume opens lesson (0 = the current one) in the browser, or the course
// page if there is no lesson URL.
func (a *App) Resume(slug string, lesson int) Result {
	n, err := a.find(slug)
	if err != nil {
		return fail(err)
	}
	u, what := n.Front.Get("url"), "el curso"
	l := n.Summarize().Current
	if lesson > 0 {
		if l, err = n.Lesson(lesson); err != nil {
			return fail(err)
		}
	}
	if l != nil && l.URL != "" {
		u, what = l.URL, fmt.Sprintf("L%d", l.Num)
	}
	if u == "" {
		return fail(fmt.Errorf("%s no tiene URL", slug))
	}
	if err := a.o.Open(u); err != nil {
		return fail(err)
	}
	return Result{OK: true, Msg: "abriendo " + what + ": " + u, Slug: slug}
}

// OpenObsidian opens the note in Obsidian.
func (a *App) OpenObsidian(slug string) Result {
	n, err := a.find(slug)
	if err != nil {
		return fail(err)
	}
	if err := a.o.Open(tui.ObsidianURI(a.o.VaultPath, n.Path)); err != nil {
		return fail(err)
	}
	return Result{OK: true, Msg: "abriendo " + slug + " en Obsidian", Slug: slug}
}

func (a *App) setStage(s importer.Stage) {
	a.stageMu.Lock()
	a.stage = s
	a.stageMu.Unlock()
}

// AddStage is the stage of the import in progress ("" = none); the page polls
// it while Add runs.
func (a *App) AddStage() string {
	a.stageMu.Lock()
	defer a.stageMu.Unlock()
	return a.stage.String()
}

// Add imports a course (master.dev or YouTube) into the catalog.
func (a *App) Add(raw string) Result {
	defer a.setStage(0)
	n, res, err := importer.Prepare(a.o.Store.Dir, strings.TrimSpace(raw), "", a.today(), a.o.Fetch, a.setStage)
	a.mu.Lock()
	if err == nil {
		err = importer.Save(n, a.setStage)
	}
	err = a.o.Failed.Track(raw, err, a.o.Now())
	a.mu.Unlock()
	if err != nil {
		return fail(err)
	}
	return Result{OK: true, Msg: tui.AddedText(n, res), Slug: n.Slug()}
}
