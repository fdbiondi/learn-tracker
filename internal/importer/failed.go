package importer

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/fdbiondi/learning-tracker/internal/core"
	"github.com/fdbiondi/learning-tracker/internal/importer/masterdev"
)

// FailLog records the imports that failed, so their URLs are not lost: a
// text file with one "time<TAB>url<TAB>error" line per failure. The lines of
// a course are removed once it is imported. An empty Path disables it.
type FailLog struct{ Path string }

// Failure is a course that could not be imported yet.
type Failure struct{ Time, URL, Err string }

const failTime = "2006-01-02 15:04"

// DefaultFailLog is $XDG_STATE_HOME/learn/add-failed.log
// (~/.local/state/learn/add-failed.log).
func DefaultFailLog() FailLog {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return FailLog{}
		}
		dir = filepath.Join(home, ".local", "state")
	}
	return FailLog{Path: filepath.Join(dir, "learn", "add-failed.log")}
}

// Track updates the log with the result of importing raw and returns err. An
// existing note (ErrExists) is not a failure. If the log cannot be written,
// the returned error says so; a course that was imported is never reported
// as failed because of the log (it just stays listed).
func (l FailLog) Track(raw string, err error, now time.Time) error {
	raw = oneLine(raw)
	if l.Path == "" || raw == "" || errors.Is(err, ErrExists) {
		return err
	}
	if err == nil {
		_ = l.remove(raw)
		return nil
	}
	if lerr := l.append(Failure{now.Format(failTime), raw, oneLine(err.Error())}); lerr != nil {
		return fmt.Errorf("%w (no se pudo registrar el fallo: %v)", err, lerr)
	}
	return err
}

// Pending lists the failed courses, oldest first, with the last failure of
// each.
func (l FailLog) Pending() ([]Failure, error) {
	lines, err := l.read()
	if err != nil {
		return nil, err
	}
	var out []Failure
	for _, line := range lines {
		f, ok := parseFailure(line)
		if !ok {
			continue
		}
		key := courseKey(f.URL)
		out = slices.DeleteFunc(out, func(o Failure) bool { return courseKey(o.URL) == key })
		out = append(out, f)
	}
	return out, nil
}

func (l FailLog) append(f Failure) error {
	if err := os.MkdirAll(filepath.Dir(l.Path), 0o700); err != nil {
		return err
	}
	w, err := os.OpenFile(l.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\t%s\t%s\n", f.Time, f.URL, f.Err)
	return errors.Join(err, w.Close())
}

// remove deletes the lines of raw's course; other lines stay as they are.
func (l FailLog) remove(raw string) error {
	lines, err := l.read()
	if err != nil {
		return err
	}
	key := courseKey(raw)
	kept := slices.DeleteFunc(slices.Clone(lines), func(s string) bool {
		f, ok := parseFailure(s)
		return ok && courseKey(f.URL) == key
	})
	if len(kept) == len(lines) {
		return nil
	}
	tmp := l.Path + ".tmp"
	if err := os.WriteFile(tmp, []byte(strings.Join(kept, "")), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, l.Path)
}

// read returns the lines, each with its line break; no file = none.
func (l FailLog) read() ([]string, error) {
	if l.Path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(l.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return slices.Collect(strings.Lines(string(b))), nil
}

func parseFailure(line string) (Failure, bool) {
	p := strings.SplitN(strings.TrimSpace(line), "\t", 3)
	if len(p) != 3 {
		return Failure{}, false
	}
	return Failure{p[0], p[1], p[2]}, true
}

// courseKey is the same for every URL of a course (any lesson, any video of
// a playlist link).
func courseKey(raw string) string {
	if ref, ok := core.ParseYouTube(raw); ok {
		return core.YouTubeCourseURL(ref)
	}
	if _, canonical, err := masterdev.NormalizeURL(raw); err == nil {
		return canonical
	}
	return raw
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
