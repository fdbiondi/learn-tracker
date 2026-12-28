package nativehost

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fdbiondi/learning-tracker/internal/config"
	"github.com/fdbiondi/learning-tracker/internal/core"
)

func setup(t *testing.T) (*Handler, string) {
	t.Helper()
	vault := t.TempDir()
	dir := filepath.Join(vault, "Cursos")
	os.MkdirAll(dir, 0o755)
	for _, f := range []string{"basic.md", "landing.md"} {
		b, err := os.ReadFile(filepath.Join("..", "core", "testdata", f))
		if err != nil {
			t.Fatal(err)
		}
		if f == "landing.md" {
			b = bytes.Replace(b, []byte("type: course\n"), []byte("type: course\nurl: https://master.dev/courses/landing/\n"), 1)
		}
		os.WriteFile(filepath.Join(dir, f), b, 0o644)
	}
	h := &Handler{
		Cfg:   &config.Config{VaultPath: vault, CoursesDir: "Cursos", AutoMark: true, DoneThreshold: 90},
		Now:   func() time.Time { return time.Date(2026, 2, 1, 22, 0, 0, 0, time.Local) },
		Fetch: func(string) (*core.Imported, error) { return nil, errors.New("offline") },
	}
	return h, dir
}

func file(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func ok(t *testing.T, r Response) Response {
	t.Helper()
	if !r.OK {
		t.Fatalf("error: %s", r.Error)
	}
	return r
}

func intp(i int) *int { return &i }

const basicURL = "https://example.com/courses/basic/"

func TestStatus(t *testing.T) {
	h, _ := setup(t)
	r := ok(t, h.Handle(Request{V: 1, Op: "status", CourseURL: basicURL}))
	if r.Config == nil || !r.Config.AutoMark || r.Config.DoneThreshold != 90 {
		t.Errorf("config %+v", r.Config)
	}
	c := r.Course
	if c == nil || c.Slug != "basic" || c.Current != 3 || len(c.Lessons) != 5 || !c.HasLessons {
		t.Fatalf("course %+v", c)
	}
	if l := c.Lessons[2]; l.State != "started" || l.PosSec != 180 || l.Chapter != "Intro" || l.DurSec != 600 {
		t.Errorf("lesson %+v", l)
	}
	r = ok(t, h.Handle(Request{V: 1, Op: "status", CourseURL: "https://master.dev/courses/none/"}))
	if r.Course != nil {
		t.Error("unknown course found")
	}
	if r := h.Handle(Request{V: 2, Op: "status"}); r.OK {
		t.Error("v2 accepted")
	}
	if r := h.Handle(Request{V: 1, Op: "nope"}); r.OK {
		t.Error("unknown op accepted")
	}
	bad := &Handler{CfgErr: errors.New("roto")}
	if r := bad.Handle(Request{V: 1, Op: "status"}); r.OK || !strings.Contains(r.Error, "roto") {
		t.Error(r)
	}
}

func TestMarkManual(t *testing.T) {
	h, dir := setup(t)
	r := ok(t, h.Handle(Request{V: 1, Op: "mark", CourseURL: basicURL, LessonURL: "/courses/basic/deep-dive/", To: true, AtSec: intp(555)}))
	if strings.Join(r.Items, " · ") != "L3 ✅ · L4 → 9:15" || r.Written != "Cursos/basic.md" {
		t.Fatalf("%+v", r)
	}
	got := file(t, dir, "basic.md")
	for _, want := range []string{
		"- [x] 03 [Basics](https://example.com/courses/basic/basics/) · 10:00 ✅ 2026-02-01\n",
		"- [/] 04 [Deep Dive](https://example.com/courses/basic/deep-dive/) · 20:00 ⏸ 9:15\n",
		"## Sesiones\n- 2026-02-01 · manual · L3 ✅ · L4 → 9:15\n",
		"current_lesson: 4\n", `position: "9:15"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if r := h.Handle(Request{V: 1, Op: "mark", CourseURL: basicURL, LessonURL: "/courses/basic/nope/"}); r.OK {
		t.Error("unknown lesson accepted")
	}
}

func TestExtSession(t *testing.T) {
	h, dir := setup(t)
	s := &Session{Date: "2026-02-01", Start: "21:12"}
	ok(t, h.Handle(Request{V: 1, Op: "session_start", CourseURL: basicURL, Session: s}))
	if !strings.Contains(file(t, dir, "basic.md"), "## Sesiones\n- 2026-02-01 21:12–21:12 · ext\n") {
		t.Fatal(file(t, dir, "basic.md"))
	}
	// Auto-mark at the end of L3.
	ok(t, h.Handle(Request{V: 1, Op: "mark", CourseURL: basicURL, LessonURL: basicURL + "basics/", Session: s, Time: "21:20"}))
	// Lesson change away from a watched lesson: position not saved.
	r := ok(t, h.Handle(Request{V: 1, Op: "mark", CourseURL: basicURL, LessonURL: basicURL + "basics/", AtSec: intp(30), IfUnwatched: true, Session: s, Time: "21:21"}))
	if r.Written != "" || len(r.Items) != 0 {
		t.Errorf("watched lesson rewritten: %+v", r)
	}
	// Toggle off on L4 at 2:05.
	r = ok(t, h.Handle(Request{V: 1, Op: "session_end", CourseURL: basicURL, LessonURL: basicURL + "deep-dive/", AtSec: intp(125), Session: s, Time: "21:40"}))
	got := file(t, dir, "basic.md")
	if !strings.Contains(got, "## Sesiones\n- 2026-02-01 21:12–21:40 · ext · L3 ✅ · L4 → 2:05\n- 2026-01-05 · manual") {
		t.Fatalf("%s", got)
	}
	if !strings.Contains(got, "last_session: 2026-02-01") {
		t.Error("last_session not updated")
	}
	// An empty session leaves the note as it was.
	before := file(t, dir, "basic.md")
	s2 := &Session{Date: "2026-02-01", Start: "23:00"}
	ok(t, h.Handle(Request{V: 1, Op: "session_start", CourseURL: basicURL, Session: s2}))
	ok(t, h.Handle(Request{V: 1, Op: "session_end", CourseURL: basicURL, LessonURL: basicURL + "basics/", AtSec: intp(40), Session: s2, Time: "23:05"}))
	if file(t, dir, "basic.md") != before {
		t.Errorf("empty session changed the note:\n%s", file(t, dir, "basic.md"))
	}
}

func player(url string) *PlayerCourse {
	return &PlayerCourse{URL: url, Title: "Landing", Teacher: "Lydia", Cover: "https://cdn/x.jpg", Chapters: []PlayerChapter{
		{Title: "Introduction", DurSec: 967, Lessons: []PlayerLesson{{Title: "Intro", URL: url + "introduction/", DurSec: 123}, {Title: "Setup", URL: url + "setup/", DurSec: 844}}},
		{Title: "Middle", DurSec: 4279, Lessons: []PlayerLesson{{Title: "Deep", URL: url + "deep/", DurSec: 4279}}},
		{Title: "Wrapping Up", DurSec: 20, Lessons: []PlayerLesson{{Title: "Bye", URL: url + "bye/", DurSec: 20}}},
	}}
}

func TestImportFillsLanding(t *testing.T) {
	h, dir := setup(t)
	url := "https://master.dev/courses/landing/"
	r := ok(t, h.Handle(Request{V: 1, Op: "import", CourseURL: url, Course: player(url)}))
	if !r.Course.HasLessons || len(r.Course.Lessons) != 4 {
		t.Fatalf("%+v", r.Course)
	}
	got := file(t, dir, "landing.md")
	if !strings.Contains(got, "## 1 · Introduction · 16:07\n- [ ] 01 [Intro](https://master.dev/courses/landing/introduction/) · 2:03\n") ||
		!strings.Contains(got, "lessons: 4\n") {
		t.Fatal(got)
	}
	if r := h.Handle(Request{V: 1, Op: "import", CourseURL: url, Course: player(url)}); r.OK {
		t.Error("second import accepted")
	}
}

func TestImportNew(t *testing.T) {
	h, dir := setup(t)
	url := "https://master.dev/courses/fresh/"
	var fetched string
	h.Fetch = func(u string) (*core.Imported, error) {
		fetched = u
		return &core.Imported{Course: core.CourseInfo{Title: "Public", Tags: []string{"ai", "tooling"}}}, nil
	}
	r := ok(t, h.Handle(Request{V: 1, Op: "import", CourseURL: url + "introduction/", Course: player(url)}))
	if fetched != url || r.Written != "Cursos/fresh.md" || r.Warning != "" {
		t.Fatalf("%q %+v", fetched, r)
	}
	got := file(t, dir, "fresh.md")
	for _, want := range []string{"url: https://master.dev/courses/fresh/\n", `title: "Landing"`, "teacher: Lydia\n", "tags: [ai, tooling]\n", "status: catalog\n", "added: 2026-02-01\n", "- [ ] 04 [Bye](https://master.dev/courses/fresh/bye/) · 0:20\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	// Offline: created without tags, with a warning.
	h.Fetch = func(string) (*core.Imported, error) { return nil, errors.New("offline") }
	url2 := "https://master.dev/courses/other/"
	r = ok(t, h.Handle(Request{V: 1, Op: "import", CourseURL: url2, Course: player(url2)}))
	if !strings.Contains(r.Warning, "offline") || !strings.Contains(file(t, dir, "other.md"), "tags: []\n") {
		t.Errorf("%+v", r)
	}
}

func TestServeFraming(t *testing.T) {
	h, _ := setup(t)
	var in, out bytes.Buffer
	WriteMessage(&in, Request{V: 1, Op: "status", CourseURL: basicURL})
	in.Write([]byte{3, 0, 0, 0})
	in.WriteString("{x}")
	if err := Serve(&in, &out, h); err != nil {
		t.Fatal(err)
	}
	var resps []Response
	for {
		b, err := ReadMessage(&out)
		if err != nil {
			break
		}
		var r Response
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatal(err)
		}
		resps = append(resps, r)
	}
	if len(resps) != 2 || !resps[0].OK || resps[0].Course.Slug != "basic" || resps[1].OK {
		t.Fatalf("%+v", resps)
	}
}

func TestInstall(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "NativeMessagingHosts")
	exe := "/home/u/go/bin/learn"
	path, res, err := Install(dir, exe, false, true)
	if err != nil || res != "dry-run: sería escrito" {
		t.Fatal(res, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("dry-run wrote")
	}
	if _, res, _ = Install(dir, exe, false, false); res != "escrito" {
		t.Fatal(res)
	}
	var m Manifest
	b, _ := os.ReadFile(path)
	if err := json.Unmarshal(b, &m); err != nil || m.Name != Name || m.Path != exe || m.Type != "stdio" ||
		len(m.AllowedOrigins) != 1 || m.AllowedOrigins[0] != "chrome-extension://"+ExtensionID+"/" {
		t.Fatalf("%s", b)
	}
	if filepath.Base(path) != Name+".json" {
		t.Error(path)
	}
	if _, res, _ = Install(dir, exe, false, false); res != "ya está instalado" {
		t.Error(res)
	}
	if _, res, _ = Install(dir, "/other/learn", false, false); !strings.Contains(res, "no se tocó") {
		t.Error(res)
	}
	if _, res, _ = Install(dir, "/other/learn", true, false); res != "reescrito" {
		t.Error(res)
	}
	if _, _, err := Install(dir, "/tmp/go-build123/b001/exe/learn", false, false); err == nil {
		t.Error("go run binary accepted")
	}
	if _, _, err := Install(dir, "learn", false, false); err == nil {
		t.Error("relative path accepted")
	}
}

func TestYouTube(t *testing.T) {
	h, dir := setup(t)
	const v = "https://www.youtube.com/watch?v=longvid0001"
	n, err := core.NewNote(core.CourseInfo{Slug: "go-yt", Source: "youtube", URL: v, Title: "Go YT",
		Chapters: []core.ChapterInfo{{Title: "Go YT", Dur: 300, Lessons: []core.LessonInfo{
			{Title: "Intro", URL: v, Dur: 100}, {Title: "Tipos", URL: v + "&t=100s", Dur: 200}}}}}, "2026-02-01")
	if err != nil {
		t.Fatal(err)
	}
	n.Path = filepath.Join(dir, "go-yt.md")
	if err := core.Write(n); err != nil {
		t.Fatal(err)
	}
	// The watch page (with a foreign list and a time) finds the note.
	r := ok(t, h.Handle(Request{V: 1, Op: "status", CourseURL: v + "&list=PLother0001&t=150s"}))
	if r.Course == nil || r.Course.Slug != "go-yt" || r.Course.URL != v || len(r.Course.Lessons) != 2 || r.Course.Lessons[1].URL != v+"&t=100s" {
		t.Fatalf("status %+v", r.Course)
	}
	s := &Session{Date: "2026-02-01", Start: "21:00"}
	ok(t, h.Handle(Request{V: 1, Op: "session_start", CourseURL: v, Session: s}))
	ok(t, h.Handle(Request{V: 1, Op: "mark", CourseURL: v, LessonURL: v, Session: s, Time: "21:05"}))
	ok(t, h.Handle(Request{V: 1, Op: "session_end", CourseURL: v, LessonURL: v + "&t=100s", AtSec: intp(65), Session: s, Time: "21:10"}))
	got := file(t, dir, "go-yt.md")
	for _, want := range []string{
		"- [x] 01 [Intro](https://www.youtube.com/watch?v=longvid0001) · 1:40 ✅ 2026-02-01\n",
		"- [/] 02 [Tipos](https://www.youtube.com/watch?v=longvid0001&t=100s) · 3:20 ⏸ 1:05\n",
		"- 2026-02-01 21:00–21:10 · ext · L1 ✅ · L2 → 1:05\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("note lacks %q:\n%s", want, got)
		}
	}
}
