package nativehost

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fdbiondi/learning-tracker/internal/config"
	"github.com/fdbiondi/learning-tracker/internal/core"
	"github.com/fdbiondi/learning-tracker/internal/importer/masterdev"
)

// Handler answers requests using core. Cfg nil means the config failed to
// load (CfgErr); every request then gets that error.
type Handler struct {
	Cfg    *config.Config
	CfgErr error
	Now    func() time.Time
	Fetch  func(url string) (*masterdev.Result, error)
}

// Handle answers one request; it never panics on bad input.
func (h *Handler) Handle(req Request) Response {
	if h.Cfg == nil {
		return fail(fmt.Errorf("config: %v", h.CfgErr))
	}
	if req.V != 1 {
		return fail(fmt.Errorf("versión de protocolo no soportada: %d", req.V))
	}
	var (
		resp Response
		err  error
	)
	switch req.Op {
	case "status":
		resp, err = h.status(req)
	case "mark":
		resp, err = h.mark(req)
	case "session_start":
		resp, err = h.sessionStart(req)
	case "session_end":
		resp, err = h.sessionEnd(req)
	case "import":
		resp, err = h.importCourse(req)
	default:
		err = fmt.Errorf("operación desconocida %q", req.Op)
	}
	if err != nil {
		return fail(err)
	}
	resp.OK = true
	resp.Config = &ConfigView{AutoMark: h.Cfg.AutoMark, DoneThreshold: h.Cfg.DoneThreshold}
	return resp
}

func fail(err error) Response { return Response{Error: err.Error()} }

func (h *Handler) today() string { return h.Now().Format("2006-01-02") }

func (h *Handler) notes() ([]*core.Note, error) {
	dir := h.Cfg.CoursesPath()
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("no existe la carpeta de cursos %s", dir)
	}
	notes, _ := core.Store{Dir: dir}.List() // unreadable notes are skipped
	return notes, nil
}

// course finds the note for req.CourseURL (ErrNotFound if none).
func (h *Handler) course(req Request) (*core.Note, error) {
	notes, err := h.notes()
	if err != nil {
		return nil, err
	}
	return core.FindByURL(notes, req.CourseURL)
}

func (h *Handler) save(n *core.Note, resp *Response) error {
	if _, err := n.Recalc(); err != nil {
		return err
	}
	if err := core.Write(n); err != nil {
		return err
	}
	resp.Written = h.rel(n.Path)
	resp.Course = h.view(n)
	return nil
}

func (h *Handler) rel(path string) string {
	if r, err := filepath.Rel(h.Cfg.VaultPath, path); err == nil {
		return r
	}
	return path
}

func (h *Handler) status(req Request) (Response, error) {
	n, err := h.course(req)
	if err == core.ErrNotFound {
		return Response{}, nil
	}
	if err != nil {
		return Response{}, err
	}
	return Response{Course: h.view(n)}, nil
}

func (h *Handler) mark(req Request) (Response, error) {
	n, err := h.course(req)
	if err != nil {
		return Response{}, err
	}
	var resp Response
	items, skipped, err := applyMark(n, req, h.markDate(req))
	if err != nil {
		return Response{}, err
	}
	if skipped {
		resp.Course = h.view(n)
		return resp, nil
	}
	if req.Session != nil {
		if err := n.AddExtSessionItems(extSession(req), req.Time, items); err != nil {
			return Response{}, err
		}
	} else {
		n.AddSessionItems(h.today(), items)
	}
	resp.Items = items
	return resp, h.save(n, &resp)
}

// markDate is the ✅ date: the session's date, or today.
func (h *Handler) markDate(req Request) string {
	if req.Session != nil {
		return req.Session.Date
	}
	return h.today()
}

// applyMark marks req.LessonURL. With IfUnwatched (automatic position save)
// it does nothing if the lesson is already watched or the position is 0.
func applyMark(n *core.Note, req Request, date string) (items []string, skipped bool, err error) {
	l, err := n.LessonByURL(req.LessonURL)
	if err != nil {
		return nil, false, err
	}
	o := core.MarkOptions{Lesson: l.Num, To: req.To, Undo: req.Undo, Date: date}
	if req.AtSec != nil {
		if *req.AtSec < 0 {
			return nil, false, fmt.Errorf("posición negativa")
		}
		o.At = core.FormatDuration(*req.AtSec)
	}
	if req.IfUnwatched && (l.State == core.Watched || (req.AtSec != nil && *req.AtSec == 0)) {
		return nil, true, nil
	}
	items, err = n.Mark(o)
	return items, false, err
}

func extSession(req Request) core.ExtSession {
	return core.ExtSession{Date: req.Session.Date, Start: req.Session.Start}
}

func (h *Handler) sessionStart(req Request) (Response, error) {
	if req.Session == nil {
		return Response{}, fmt.Errorf("falta session")
	}
	n, err := h.course(req)
	if err != nil {
		return Response{}, err
	}
	if err := n.StartExtSession(extSession(req)); err != nil {
		return Response{}, err
	}
	var resp Response
	return resp, h.save(n, &resp)
}

// sessionEnd saves the position of the current lesson (if given and the
// lesson is not watched) and closes the live line.
func (h *Handler) sessionEnd(req Request) (Response, error) {
	if req.Session == nil {
		return Response{}, fmt.Errorf("falta session")
	}
	n, err := h.course(req)
	if err != nil {
		return Response{}, err
	}
	var resp Response
	if req.LessonURL != "" && req.AtSec != nil {
		req.IfUnwatched = true
		items, skipped, err := applyMark(n, req, req.Session.Date)
		if err != nil {
			return Response{}, err
		}
		if !skipped {
			if err := n.AddExtSessionItems(extSession(req), req.Time, items); err != nil {
				return Response{}, err
			}
			resp.Items = items
		}
	}
	if _, err := n.EndExtSession(extSession(req), req.Time); err != nil {
		return Response{}, err
	}
	return resp, h.save(n, &resp)
}

// importCourse creates the note from the player structure (plus tags and
// missing metadata from the public page), or fills the lessons of a note
// imported from a landing.
func (h *Handler) importCourse(req Request) (Response, error) {
	pc := req.Course
	if pc == nil || len(pc.Chapters) == 0 {
		return Response{}, fmt.Errorf("faltan los capítulos del player")
	}
	chapters := make([]core.ChapterInfo, len(pc.Chapters))
	for i, c := range pc.Chapters {
		ci := core.ChapterInfo{Title: strings.TrimSpace(c.Title), Dur: c.DurSec}
		for _, l := range c.Lessons {
			if l.URL == "" || l.Title == "" {
				return Response{}, fmt.Errorf("lección incompleta en %q", c.Title)
			}
			ci.Lessons = append(ci.Lessons, core.LessonInfo{Title: strings.TrimSpace(l.Title), URL: l.URL, Dur: l.DurSec})
		}
		chapters[i] = ci
	}
	notes, err := h.notes()
	if err != nil {
		return Response{}, err
	}
	var resp Response
	if n, err := core.FindByURL(notes, req.CourseURL); err == nil {
		if err := n.FillLessons(chapters); err != nil {
			return Response{}, err
		}
		return resp, h.save(n, &resp)
	}
	slug, canonical, err := masterdev.NormalizeURL(req.CourseURL)
	if err != nil {
		return Response{}, err
	}
	path := filepath.Join(h.Cfg.CoursesPath(), slug+".md")
	if _, err := os.Stat(path); err == nil {
		return Response{}, fmt.Errorf("ya existe %s con otra url", h.rel(path))
	}
	ci := core.CourseInfo{Slug: slug, Source: masterdev.Source, URL: canonical,
		Title: pc.Title, Teacher: pc.Teacher, Cover: pc.Cover, Chapters: chapters}
	if pub, err := h.Fetch(canonical); err != nil {
		resp.Warning = "sin tags: no se pudo leer la página pública (" + err.Error() + ")"
	} else {
		ci.Tags = pub.Course.Tags
		if ci.Title == "" {
			ci.Title = pub.Course.Title
		}
		if ci.Teacher == "" {
			ci.Teacher = pub.Course.Teacher
		}
		if ci.Cover == "" {
			ci.Cover = pub.Course.Cover
		}
	}
	if ci.Title == "" {
		ci.Title = slug
	}
	n, err := core.NewNote(ci, h.today())
	if err != nil {
		return Response{}, err
	}
	n.Path = path
	return resp, h.save(n, &resp)
}

func (h *Handler) view(n *core.Note) *CourseView {
	s := n.Summarize()
	v := &CourseView{Slug: n.Slug(), Title: n.Title(), URL: n.Front.Get("url"), Status: n.Status(), Path: h.rel(n.Path),
		HasLessons: n.HasLessons(), Progress: s.Progress, Lessons: []LessonView{}}
	if s.Current != nil {
		v.Current = s.Current.Num
	}
	for _, l := range n.Lessons() {
		lv := LessonView{Num: l.Num, Title: l.Title, URL: l.URL, Chapter: l.Chap.Title, DurSec: l.Dur, PosSec: l.Pos}
		switch l.State {
		case core.Watched:
			lv.State = "watched"
		case core.Started:
			lv.State = "started"
		default:
			lv.State = "pending"
		}
		v.Lessons = append(v.Lessons, lv)
	}
	return v
}
