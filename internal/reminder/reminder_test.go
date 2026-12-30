package reminder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnits(t *testing.T) {
	timer := string(Timer())
	for _, w := range []string{"OnCalendar=*-*-* 09:00:00", "Persistent=true", "WantedBy=timers.target"} {
		if !strings.Contains(timer, w) {
			t.Errorf("timer lacks %q", w)
		}
	}
	if s := string(Service("/usr/bin/learn")); !strings.Contains(s, "ExecStart=/usr/bin/learn stale --notify") || !strings.Contains(s, "Type=oneshot") {
		t.Errorf("service = %s", s)
	}
}

func TestInstall(t *testing.T) {
	dir := t.TempDir()
	files, err := Install(dir, "/usr/bin/learn", false, false)
	if err != nil || len(files) != 2 || files[0].Result != "escrito" {
		t.Fatalf("%v %v", files, err)
	}
	files, _ = Install(dir, "/usr/bin/learn", false, false)
	if files[0].Result != "ya está instalado" {
		t.Errorf("idempotent: %v", files)
	}
	files, _ = Install(dir, "/opt/learn", false, false)
	if !strings.Contains(files[0].Result, "difiere") {
		t.Errorf("no force: %v", files)
	}
	b, _ := os.ReadFile(filepath.Join(dir, ServiceName))
	if !strings.Contains(string(b), "/usr/bin/learn") {
		t.Error("overwritten without force")
	}
	files, _ = Install(dir, "/opt/learn", true, false)
	if files[0].Result != "reescrito" {
		t.Errorf("force: %v", files)
	}
	if _, err := Install(dir, "learn", false, false); err == nil {
		t.Error("relative path accepted")
	}
}

func TestUninstall(t *testing.T) {
	dir := t.TempDir()
	Install(dir, "/usr/bin/learn", false, false)
	if _, err := Uninstall(dir, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, TimerName)); err != nil {
		t.Error("dry-run removed")
	}
	if _, err := Uninstall(dir, false); err != nil {
		t.Fatal(err)
	}
	files, _ := Uninstall(dir, false)
	if files[0].Result != "no estaba" {
		t.Errorf("%v", files)
	}
}
