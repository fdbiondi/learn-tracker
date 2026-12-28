package desktopentry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstall(t *testing.T) {
	dir := t.TempDir()
	entry := filepath.Join(dir, "applications", "learn-desktop.desktop")
	icon := filepath.Join(dir, "icons", "hicolor", "scalable", "apps", "learn-desktop.svg")
	results := func(fs []File) string {
		var r []string
		for _, f := range fs {
			r = append(r, f.Result)
		}
		return strings.Join(r, ", ")
	}

	fs, err := Install(dir, "/home/u/go/bin/learn-desktop", false, true)
	if err != nil || results(fs) != "dry-run: sería escrito, dry-run: sería escrito" {
		t.Fatalf("dry-run: %v %v", fs, err)
	}
	if _, err := os.Stat(entry); !os.IsNotExist(err) {
		t.Fatal("dry-run wrote the entry")
	}

	fs, err = Install(dir, "/home/u/go/bin/learn-desktop", false, false)
	if err != nil || results(fs) != "escrito, escrito" || fs[0].Path != entry || fs[1].Path != icon {
		t.Fatalf("install: %v %v", fs, err)
	}
	b, _ := os.ReadFile(entry)
	for _, want := range []string{"Exec=/home/u/go/bin/learn-desktop\n", "Icon=learn-desktop\n", "StartupWMClass=learn-desktop\n", "Name=Learning\n"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("entry lacks %q:\n%s", want, b)
		}
	}
	if b, _ := os.ReadFile(icon); string(b) != string(Icon) {
		t.Error("icon differs")
	}

	fs, _ = Install(dir, "/home/u/go/bin/learn-desktop", false, false)
	if results(fs) != "ya está instalado, ya está instalado" {
		t.Errorf("again: %v", fs)
	}
	fs, _ = Install(dir, "/opt/learn-desktop", false, false)
	if results(fs) != "existe y difiere: no se tocó (usar --force), ya está instalado" {
		t.Errorf("different: %v", fs)
	}
	fs, _ = Install(dir, "/opt/learn-desktop", true, false)
	if results(fs) != "reescrito, ya está instalado" {
		t.Errorf("force: %v", fs)
	}

	if _, err := Install(dir, "learn-desktop", false, false); err == nil {
		t.Error("relative path should fail")
	}
	if _, err := Install(dir, "/tmp/go-build123/b001/exe/learn-desktop", false, false); err == nil {
		t.Error("go run binary should fail")
	}
}
