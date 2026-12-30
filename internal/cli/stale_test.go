package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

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
