package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/fdbiondi/learning-tracker/internal/core"
	"github.com/fdbiondi/learning-tracker/internal/importer"
	"github.com/fdbiondi/learning-tracker/internal/nativehost"
)

const coursesDir = "Cursos"

// setup builds a temp vault with the core fixtures and a config pointing to it.
func setup(t *testing.T) string {
	t.Helper()
	vault := t.TempDir()
	cfgHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgHome)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("LEARN_VAULT", vault)
	os.MkdirAll(filepath.Join(cfgHome, "learn"), 0o755)
	os.WriteFile(filepath.Join(cfgHome, "learn", "config.toml"), []byte(`courses_dir = "`+coursesDir+`"`), 0o644)
	os.MkdirAll(filepath.Join(vault, ".obsidian"), 0o755)
	dir := filepath.Join(vault, coursesDir)
	os.MkdirAll(dir, 0o755)
	for _, f := range []string{"basic.md", "loose.md", "landing.md"} {
		b, err := os.ReadFile(filepath.Join("..", "core", "testdata", f))
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, f), b, 0o644)
	}
	Now = func() time.Time { return time.Date(2026, 2, 1, 10, 0, 0, 0, time.Local) }
	t.Cleanup(func() { Now = time.Now })
	return vault
}

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := NewRoot()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func mustRun(t *testing.T, args ...string) string {
	t.Helper()
	out, err := run(t, args...)
	if err != nil {
		t.Fatalf("learn %v: %v\n%s", args, err, out)
	}
	return out
}

func note(t *testing.T, vault, slug string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(vault, coursesDir, slug+".md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestLs(t *testing.T) {
	setup(t)
	out := mustRun(t, "ls")
	if !strings.Contains(out, "En curso (1)") || !strings.Contains(out, "basic") || strings.Contains(out, "loose") {
		t.Errorf("ls:\n%s", out)
	}
	if !strings.Contains(out, "L3 3:00") || !strings.Contains(out, "7:00") || !strings.Contains(out, "0:32") {
		t.Errorf("ls columns:\n%s", out)
	}
	out = mustRun(t, "ls", "--all")
	for _, want := range []string{"Mis deseos (1)", "Catálogo (1)", "Terminados (0)", "Abandonados (0)"} {
		if !strings.Contains(out, want) {
			t.Errorf("ls --all missing %q:\n%s", want, out)
		}
	}
}

func TestMarkCommand(t *testing.T) {
	vault := setup(t)
	mustRun(t, "mark", "bas", "4", "--to", "--at", "-5:00")
	got := note(t, vault, "basic")
	for _, want := range []string{
		"- [x] 03 [Basics](https://example.com/courses/basic/basics/) · 10:00 ✅ 2026-02-01\n",
		"- [/] 04 [Deep Dive](https://example.com/courses/basic/deep-dive/) · 20:00 ⏸ 15:00\n",
		"## Sesiones\n- 2026-02-01 · manual · L3 ✅ · L4 → 15:00\n",
		"\ncurrent_lesson: 4\nposition: \"15:00\"\nlesson_left: \"5:00\"\nlast_session: 2026-02-01\n",
		"\ndone_lessons: 3\n", "\nprogress: 80\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	mustRun(t, "mark", "basic", "4")
	got = note(t, vault, "basic")
	if !strings.Contains(got, "- 2026-02-01 · manual · L3 ✅ · L4 → 15:00 · L4 ✅\n") || !strings.Contains(got, "\ncurrent_lesson: 5\nposition:\n") {
		t.Errorf("second mark:\n%s", got)
	}
	if _, err := run(t, "mark", "basic", "99"); err == nil {
		t.Error("unknown lesson should fail")
	}
	if _, err := run(t, "mark", "nope", "1"); err == nil {
		t.Error("unknown course should fail")
	}
}

func TestStatusCommands(t *testing.T) {
	vault := setup(t)
	mustRun(t, "wish", "landing", "1")
	if l, lo := note(t, vault, "landing"), note(t, vault, "loose"); !strings.Contains(l, "status: wishlist\npriority: 1\n") || !strings.Contains(lo, "priority: 2\n") {
		t.Errorf("wish:\n%s\n%s", l, lo)
	}
	mustRun(t, "prio", "loose", "1")
	if l := note(t, vault, "landing"); !strings.Contains(l, "priority: 2\n") {
		t.Errorf("prio:\n%s", l)
	}
	mustRun(t, "start", "loose")
	if lo, l := note(t, vault, "loose"), note(t, vault, "landing"); !strings.Contains(lo, "status: in-progress\npriority:\n") || !strings.Contains(lo, "\nstarted: 2026-02-01\n") || !strings.Contains(l, "priority: 1\n") {
		t.Errorf("start:\n%s\n%s", lo, l)
	}
	mustRun(t, "done", "basic")
	if b := note(t, vault, "basic"); !strings.Contains(b, "\nfinished: 2026-02-01\n") || !strings.Contains(b, "\nstarted: 2026-01-02\n") {
		t.Errorf("done:\n%s", b)
	}
	if _, err := run(t, "prio", "basic", "1"); err == nil {
		t.Error("prio on a non-wishlist course should fail")
	}
	out := mustRun(t, "drop", "basic")
	if !strings.Contains(out, "escrito: "+filepath.Join(coursesDir, "basic.md")) {
		t.Errorf("drop: %s", out)
	}
}

func TestSync(t *testing.T) {
	vault := setup(t)
	path := filepath.Join(vault, coursesDir, "basic.md")
	before := note(t, vault, "basic")
	out := mustRun(t, "sync", "--dry-run")
	if !strings.Contains(out, "cambiaría: "+filepath.Join(coursesDir, "loose.md")) || strings.Contains(out, "basic.md") {
		t.Errorf("sync --dry-run:\n%s", out)
	}
	// Hand edit: tick lesson 4 in Obsidian.
	os.WriteFile(path, []byte(strings.Replace(before, "- [ ] 04", "- [x] 04", 1)), 0o644)
	out = mustRun(t, "sync")
	if !strings.Contains(out, "3 notas, 3 con cambios") {
		t.Errorf("sync:\n%s", out)
	}
	if b := note(t, vault, "basic"); !strings.Contains(b, "\ndone_lessons: 3\n") || !strings.Contains(b, "\nremaining_min: 12\n") {
		t.Errorf("after sync:\n%s", b)
	}
	if out := mustRun(t, "sync"); !strings.Contains(out, "3 notas, 0 con cambios") {
		t.Errorf("second sync:\n%s", out)
	}
}

func TestAddFailed(t *testing.T) {
	setup(t)
	const u = "https://master.dev/courses/demo/"
	boom := true
	Fetch = func(string, importer.Progress) (*core.Imported, error) {
		if boom {
			return nil, errors.New("sin red " + strings.Repeat("x", 300))
		}
		return &core.Imported{Course: core.CourseInfo{Slug: "demo", Source: "master.dev", URL: u, Title: "Demo",
			Chapters: []core.ChapterInfo{{Title: "Intro", Dur: 60}}}}, nil
	}
	t.Cleanup(func() { Fetch = nil })
	const none = "no hay cursos fallidos pendientes\n"
	run(t, "add", u, "--dry-run")
	if out := mustRun(t, "add", "--failed"); out != none {
		t.Errorf("dry-run recorded:\n%s", out)
	}
	if _, err := run(t, "add", u); err == nil || !strings.HasPrefix(err.Error(), "sin red") {
		t.Errorf("add: %v", err)
	}
	if out := mustRun(t, "add", "--failed"); !strings.HasPrefix(out, "2026-02-01 10:00  "+u+"\n    sin red x") || !strings.HasSuffix(out, "x…\n") {
		t.Errorf("--failed:\n%s", out)
	}
	boom = false
	mustRun(t, "add", u)
	run(t, "add", u) // ya existe
	if out := mustRun(t, "add", "--failed"); out != none {
		t.Errorf("after import:\n%s", out)
	}
	for _, args := range [][]string{{"add"}, {"add", "--failed", u}, {"add", "--failed", "--dry-run"}} {
		if _, err := run(t, args...); err == nil {
			t.Errorf("%v should fail", args)
		}
	}
}

func TestAdd(t *testing.T) {
	vault := setup(t)
	Fetch = func(u string, _ importer.Progress) (*core.Imported, error) {
		if _, ok := core.ParseYouTube(u); ok {
			return &core.Imported{Warning: "se omitieron 1 videos privados o borrados", Course: core.CourseInfo{
				Slug: "go-en-youtube", Source: "youtube", URL: "https://www.youtube.com/watch?v=longvid0001", Title: "Go en YouTube", Teacher: "Canal",
				Chapters: []core.ChapterInfo{{Title: "Go en YouTube", Dur: 300, Lessons: []core.LessonInfo{
					{Title: "Intro", URL: "https://www.youtube.com/watch?v=longvid0001", Dur: 100},
					{Title: "Tipos", URL: "https://www.youtube.com/watch?v=longvid0001&t=100s", Dur: 200}}}},
			}}, nil
		}
		return &core.Imported{Course: core.CourseInfo{
			Slug: "demo", Source: "master.dev", URL: "https://master.dev/courses/demo/", Title: "Demo", Teacher: "Grace Hopper",
			Tags:     []string{"devops"},
			Chapters: []core.ChapterInfo{{Title: "Intro", Dur: 407, Lessons: []core.LessonInfo{{Title: "Hi", URL: "https://master.dev/courses/demo/hi/", Dur: 407}}}},
		}}, nil
	}
	t.Cleanup(func() { Fetch = nil })
	out := mustRun(t, "add", "https://master.dev/courses/demo/", "--dry-run")
	if _, err := os.Stat(filepath.Join(vault, coursesDir, "demo.md")); err == nil || !strings.Contains(out, "status: catalog") {
		t.Errorf("dry-run wrote or printed nothing:\n%s", out)
	}
	mustRun(t, "add", "https://master.dev/courses/demo/")
	if got := note(t, vault, "demo"); !strings.Contains(got, "added: 2026-02-01\n") || !strings.Contains(got, "- [ ] 01 [Hi](https://master.dev/courses/demo/hi/) · 6:47\n") {
		t.Errorf("add:\n%s", got)
	}
	if _, err := run(t, "add", "https://master.dev/courses/demo/"); err == nil {
		t.Error("existing note should fail")
	}
	if _, err := run(t, "add", "https://example.com/x"); err == nil {
		t.Error("non master.dev URL should fail")
	}
	out = mustRun(t, "add", "https://youtu.be/longvid0001", "--slug", "go-yt")
	if !strings.Contains(out, "aviso: se omitieron 1 videos") {
		t.Errorf("youtube add output:\n%s", out)
	}
	if got := note(t, vault, "go-yt"); !strings.Contains(got, "source: youtube\n") ||
		!strings.Contains(got, "- [ ] 02 [Tipos](https://www.youtube.com/watch?v=longvid0001&t=100s) · 3:20\n") {
		t.Errorf("youtube add:\n%s", got)
	}
	if _, err := run(t, "add", "https://youtu.be/longvid0001", "--slug", "go-yt"); err == nil {
		t.Error("existing --slug should fail")
	}
	if _, err := run(t, "add", "https://youtu.be/longvid0001", "--slug", "Mal Slug"); err == nil {
		t.Error("invalid --slug should fail")
	}
	mustRun(t, "add", "https://youtu.be/longvid0001")
	note(t, vault, "go-en-youtube")
}

// runSplit runs learn with stdout and stderr in separate buffers.
func runSplit(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	root := NewRoot()
	var o, e bytes.Buffer
	root.SetOut(&o)
	root.SetErr(&e)
	root.SetArgs(args)
	err = root.Execute()
	return o.String(), e.String(), err
}

// runIn runs learn with the given stdin.
func runIn(t *testing.T, in string, args ...string) (string, error) {
	t.Helper()
	root := NewRoot()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetIn(strings.NewReader(in))
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func TestRemove(t *testing.T) {
	vault := setup(t)
	orig := stdinIsTerminal
	t.Cleanup(func() { stdinIsTerminal = orig })
	stdinIsTerminal = func(io.Reader) bool { return true }
	landing := filepath.Join(vault, coursesDir, "landing.md")
	before := note(t, vault, "landing")

	for _, in := range []string{"n\n", "", "\n", "no\n"} {
		out, err := runIn(t, in, "remove", "landing")
		if err != nil || !strings.Contains(out, "cancelado") || !strings.Contains(out, "«Landing»") {
			t.Fatalf("cancel %q: %v\n%s", in, err, out)
		}
		if note(t, vault, "landing") != before {
			t.Fatal("note changed after cancel")
		}
	}

	out, err := runIn(t, "S\n", "remove", "land")
	if err != nil || !strings.Contains(out, "quitado: landing → "+filepath.Join(".trash", "landing.md")) {
		t.Fatalf("remove: %v\n%s", err, out)
	}
	if _, err := os.Stat(landing); !os.IsNotExist(err) {
		t.Error("original still exists")
	}
	got, err := os.ReadFile(filepath.Join(vault, ".trash", "landing.md"))
	if err != nil || string(got) != before {
		t.Errorf("trash content differs: %v", err)
	}
}

func TestRemoveRefusals(t *testing.T) {
	vault := setup(t)
	orig := stdinIsTerminal
	t.Cleanup(func() { stdinIsTerminal = orig })

	// Not interactive: nothing is moved.
	stdinIsTerminal = func(io.Reader) bool { return false }
	if _, err := runIn(t, "s\n", "remove", "landing"); err == nil || !strings.Contains(err.Error(), "terminal interactiva") {
		t.Errorf("non-interactive: %v", err)
	}
	if _, err := os.Stat(filepath.Join(vault, coursesDir, "landing.md")); err != nil {
		t.Error("landing moved without a terminal")
	}

	stdinIsTerminal = func(io.Reader) bool { return true }
	// Course outside the Catálogo: error, no question.
	out, err := runIn(t, "s\n", "remove", "loose")
	if err == nil || !strings.Contains(err.Error(), "no está en el Catálogo") || strings.Contains(out, "[s/N]") {
		t.Errorf("loose: %v\n%s", err, out)
	}
	// Started course back in the Catálogo.
	mustRun(t, "catalog", "basic")
	out, err = runIn(t, "s\n", "remove", "basic")
	if err == nil || !strings.Contains(err.Error(), "ya fue empezado") || strings.Contains(out, "[s/N]") {
		t.Errorf("started: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(vault, coursesDir, "basic.md")); err != nil {
		t.Error("basic moved")
	}
	c, _, _ := NewRoot().Find([]string{"remove"})
	if c.Flags().HasFlags() {
		t.Error("remove must not have flags to skip confirmation")
	}
}

func TestAddProgress(t *testing.T) {
	const u = "https://master.dev/courses/demo/"
	fail := false
	Fetch = func(_ string, p importer.Progress) (*core.Imported, error) {
		if p != nil {
			p(importer.StageLessons)
		}
		if fail {
			return nil, errors.New("sin red")
		}
		return &core.Imported{Course: core.CourseInfo{Slug: "demo", Source: "master.dev", URL: u, Title: "Demo",
			Chapters: []core.ChapterInfo{{Title: "Intro", Dur: 60}}}}, nil
	}
	orig := isTerminal
	t.Cleanup(func() { Fetch = nil; isTerminal = orig })

	// Not a terminal: stderr stays empty.
	isTerminal = func(io.Writer) bool { return false }
	vaultPlain := setup(t)
	plainOut, plainErr, err := runSplit(t, "add", u)
	if err != nil || plainErr != "" {
		t.Fatalf("no tty: err=%v stderr=%q", err, plainErr)
	}

	// Terminal: stages on stderr, cleared at the end, same stdout.
	isTerminal = func(io.Writer) bool { return true }
	vault := setup(t)
	out, errOut, err := runSplit(t, "add", u)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(out, vault, "VAULT") != strings.ReplaceAll(plainOut, vaultPlain, "VAULT") {
		t.Errorf("stdout differs:\n%q\n%q", out, plainOut)
	}
	for _, want := range []string{"consultando la fuente", "leyendo lecciones", "guardando"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr lacks %q: %q", want, errOut)
		}
	}
	if !strings.HasSuffix(errOut, clearLine) || strings.Contains(out, "\x1b") {
		t.Errorf("stderr=%q stdout=%q", errOut, out)
	}

	// Error: the line is cleared and the error is the same.
	fail = true
	setup(t)
	out, errOut, err = runSplit(t, "add", u)
	if err == nil || err.Error() != "sin red" || out != "" {
		t.Errorf("err=%v stdout=%q", err, out)
	}
	if !strings.HasSuffix(errOut, clearLine) || !strings.Contains(errOut, "leyendo lecciones") {
		t.Errorf("stderr on error: %q", errOut)
	}
}

func TestInitAndConfig(t *testing.T) {
	vault := setup(t)
	out := mustRun(t, "init")
	for _, want := range []string{
		filepath.Join(coursesDir, "_templates", "course.md") + ": creado",
		filepath.Join(coursesDir, "Courses.base") + ": creado",
		filepath.Join(".obsidian", "templates.json") + ": creado",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("init missing %q:\n%s", want, out)
		}
	}
	// _templates/course.md must not be read as a course.
	if out := mustRun(t, "sync"); !strings.Contains(out, "3 notas") {
		t.Errorf("sync after init:\n%s", out)
	}
	out = mustRun(t, "config", "--vault", vault)
	if !strings.Contains(out, "(--vault)") || !regexp.MustCompile(`courses_dir\s+Cursos\s+\(archivo\)`).MatchString(out) ||
		!regexp.MustCompile(`yt_keep_langs\s+es, en\s+\(default\)`).MatchString(out) || !regexp.MustCompile(`yt_lang\s+es\s+\(default\)`).MatchString(out) {
		t.Errorf("config:\n%s", out)
	}
}

func TestNativeHost(t *testing.T) {
	origin := "chrome-extension://" + nativehost.ExtensionID + "/"
	// Explicit subcommand, and the way Chrome runs it (origin only).
	for _, args := range [][]string{{"native-host", origin}, hostArgs([]string{origin})} {
		testNativeHost(t, args)
	}
	if got := hostArgs([]string{"ls", "--all"}); strings.Join(got, " ") != "ls --all" {
		t.Errorf("hostArgs changed normal args: %v", got)
	}
}

func testNativeHost(t *testing.T, args []string) {
	setup(t)
	var in bytes.Buffer
	nativehost.WriteMessage(&in, nativehost.Request{V: 1, Op: "status", CourseURL: "https://example.com/courses/basic/"})
	root := NewRoot()
	var out bytes.Buffer
	root.SetIn(&in)
	root.SetOut(&out)
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	msg, err := nativehost.ReadMessage(&out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(msg), `"ok":true`) || !strings.Contains(string(msg), `"slug":"basic"`) || out.Len() != 0 {
		t.Fatalf("%s / rest %q", msg, out.String())
	}
}

func TestNativeHostBadConfig(t *testing.T) {
	setup(t)
	os.WriteFile(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "learn", "config.toml"), []byte("nope = 1"), 0o644)
	var in, out bytes.Buffer
	nativehost.WriteMessage(&in, nativehost.Request{V: 1, Op: "status"})
	root := NewRoot()
	root.SetIn(&in)
	root.SetOut(&out)
	root.SetArgs([]string{"native-host"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	msg, _ := nativehost.ReadMessage(&out)
	if !strings.Contains(string(msg), "claves desconocidas") {
		t.Fatalf("%s", msg)
	}
}

func TestNativeHostInstallRefusesGoBuild(t *testing.T) {
	setup(t)
	// The test binary lives in go-build: install refuses it (Install itself
	// is tested in nativehost).
	if _, err := run(t, "native-host", "install", "--dry-run"); err == nil || !strings.Contains(err.Error(), "go install") {
		t.Fatal(err)
	}
}

func TestStats(t *testing.T) {
	setup(t)
	Now = func() time.Time { return time.Date(2026, 1, 8, 10, 0, 0, 0, time.Local) }
	out := mustRun(t, "stats")
	for _, want := range []string{
		"últimos 7 días: 13m · ritmo 4 sem: 3m/sem",
		"Sellos de la semana (2)",
		"2026-01-05  basic  L3 → 3:00",
		"En curso (1)",
		"basic  falta 32m  llega mié 18 mar",
		"Mis deseos (1)",
		"1  loose  falta 20m",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("stats lacks %q:\n%s", want, out)
		}
	}
}

func addStale(t *testing.T, vault string) {
	t.Helper()
	body := "---\ntype: course\ntitle: Otro\nstatus: in-progress\nstarted: 2026-01-29\n---\n\n## 1 · A\n- [ ] 01 One · 10:00\n"
	if err := os.WriteFile(filepath.Join(vault, coursesDir, "otro.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fakeNotify(t *testing.T) *[][2]string {
	t.Helper()
	var calls [][2]string
	old := notify
	notify = func(s, b string) error { calls = append(calls, [2]string{s, b}); return nil }
	t.Cleanup(func() { notify = old })
	return &calls
}

func TestStaleNotify(t *testing.T) {
	vault := setup(t)
	addStale(t, vault)
	calls := fakeNotify(t)
	mustRun(t, "stale", "--notify")
	if len(*calls) != 1 {
		t.Fatalf("calls = %v", *calls)
	}
	c := (*calls)[0]
	if c[0] != "2 cursos quietos" || !strings.Contains(c[1], "Basic Course (27 días)") || !strings.Contains(c[1], "Otro (3 días)") {
		t.Errorf("call = %q", c)
	}
}

func TestStaleNotifyNone(t *testing.T) {
	setup(t)
	calls := fakeNotify(t)
	Now = func() time.Time { return time.Date(2026, 1, 6, 10, 0, 0, 0, time.Local) }
	mustRun(t, "stale", "--notify")
	if len(*calls) != 0 {
		t.Fatalf("calls = %v", *calls)
	}
	if out := mustRun(t, "stale"); !strings.Contains(out, "no hay cursos quietos") {
		t.Errorf("out = %q", out)
	}
}

func TestStaleList(t *testing.T) {
	vault := setup(t)
	addStale(t, vault)
	out := mustRun(t, "stale")
	for _, w := range []string{"basic  quieto hace 27 días  Basic Course", "otro  quieto hace 3 días  Otro"} {
		if !strings.Contains(out, w) {
			t.Errorf("lacks %q:\n%s", w, out)
		}
	}
}

func TestReminderInstallUninstall(t *testing.T) {
	setup(t)
	var calls []string
	oldSys, oldExe := systemctl, executable
	systemctl = func(args ...string) error { calls = append(calls, strings.Join(args, " ")); return nil }
	executable = func() (string, error) { return "/usr/local/bin/learn", nil }
	t.Cleanup(func() { systemctl, executable = oldSys, oldExe })
	units := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "systemd", "user")

	mustRun(t, "reminder", "install", "--dry-run")
	if _, err := os.Stat(filepath.Join(units, "learn-stale.timer")); err == nil || len(calls) != 0 {
		t.Fatalf("dry-run wrote or called: %v", calls)
	}
	mustRun(t, "reminder", "install")
	for _, f := range []string{"learn-stale.service", "learn-stale.timer"} {
		if _, err := os.Stat(filepath.Join(units, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	if got := strings.Join(calls, "|"); got != "daemon-reload|enable --now learn-stale.timer" {
		t.Errorf("calls = %s", got)
	}
	calls = nil
	mustRun(t, "reminder", "uninstall")
	if _, err := os.Stat(filepath.Join(units, "learn-stale.timer")); err == nil {
		t.Error("timer not removed")
	}
	if got := strings.Join(calls, "|"); got != "disable --now learn-stale.timer|daemon-reload" {
		t.Errorf("calls = %s", got)
	}
}
