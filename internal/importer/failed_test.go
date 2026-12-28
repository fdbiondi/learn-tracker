package importer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFailLog(t *testing.T) {
	l := FailLog{Path: filepath.Join(t.TempDir(), "learn", "add-failed.log")}
	at := func(min int) time.Time { return time.Date(2026, 12, 24, 12, min, 0, 0, time.Local) }
	pending := func() string {
		t.Helper()
		list, err := l.Pending()
		if err != nil {
			t.Fatal(err)
		}
		var s []string
		for _, f := range list {
			s = append(s, f.Time+"|"+f.URL+"|"+f.Err)
		}
		return strings.Join(s, "\n")
	}
	const pl, md = "https://www.youtube.com/watch?v=vid0000001a&list=PLtest0001", "https://master.dev/courses/demo/intro/"

	// Nothing to record: no file.
	l.Track(pl, nil, at(0))
	l.Track(" ", errors.New("boom"), at(0))
	exists := fmt.Errorf("%w demo.md", ErrExists)
	if err := l.Track(md, exists, at(0)); err != exists {
		t.Errorf("Track must return err: %v", err)
	}
	if _, err := os.Stat(l.Path); err == nil || pending() != "" {
		t.Error("log created without failures")
	}

	boom := errors.New("yt-dlp:\n\tboom")
	if err := l.Track(pl, boom, at(1)); err != boom {
		t.Errorf("Track must return err: %v", err)
	}
	l.Track(md, errors.New("sin red"), at(2))
	l.Track("https://www.youtube.com/playlist?list=PLtest0001", errors.New("otra vez"), at(3))
	want := "2026-12-24 12:02|" + md + "|sin red\n2026-12-24 12:03|https://www.youtube.com/playlist?list=PLtest0001|otra vez"
	if got := pending(); got != want {
		t.Errorf("pending:\n%s\nwant:\n%s", got, want)
	}
	if b, _ := os.ReadFile(l.Path); !strings.HasPrefix(string(b), "2026-12-24 12:01\t"+pl+"\tyt-dlp: boom\n") {
		t.Errorf("file:\n%s", b)
	}

	// Existing note: stays. Imported (any URL of the course): removed.
	l.Track(md, exists, at(4))
	l.Track(pl, nil, at(4))
	if got := pending(); got != "2026-12-24 12:02|"+md+"|sin red" {
		t.Errorf("after import:\n%s", got)
	}
	l.Track("https://master.dev/courses/demo/", nil, at(5))
	if got := pending(); got != "" {
		t.Errorf("after both:\n%s", got)
	}

	// Disabled, and not writable.
	if err := (FailLog{}).Track(pl, boom, at(6)); err != boom {
		t.Error(err)
	}
	bad := FailLog{Path: filepath.Join(l.Path, "x", "y")}
	if err := bad.Track(pl, boom, at(6)); !errors.Is(err, boom) || !strings.Contains(err.Error(), "no se pudo registrar") {
		t.Errorf("unwritable log: %v", err)
	}
}

func TestDefaultFailLog(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "/state")
	if p := DefaultFailLog().Path; p != "/state/learn/add-failed.log" {
		t.Error(p)
	}
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("HOME", "/home/u")
	if p := DefaultFailLog().Path; p != "/home/u/.local/state/learn/add-failed.log" {
		t.Error(p)
	}
}
