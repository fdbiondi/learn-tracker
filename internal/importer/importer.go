// Package importer picks the source of a course URL (master.dev or YouTube)
// and builds the new note, shared by `learn add` and the `a` action of the
// TUI and the desktop app.
package importer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/fdbiondi/learning-tracker/internal/core"
	"github.com/fdbiondi/learning-tracker/internal/importer/masterdev"
	"github.com/fdbiondi/learning-tracker/internal/importer/youtube"
)

// Func fetches a course by URL.
type Func func(url string) (*core.Imported, error)

// New returns the fetcher for every source; yt is the configured YouTube
// fetcher (yt-dlp path and title languages).
func New(yt youtube.Fetcher) Func {
	return func(raw string) (*core.Imported, error) {
		if _, ok := core.ParseYouTube(raw); ok {
			return yt.Fetch(raw)
		}
		return masterdev.Fetch(raw)
	}
}

// Check validates a URL before fetching. slug is known only for master.dev
// (YouTube's comes from the title); label names the course in messages.
func Check(raw string) (slug, label string, err error) {
	if ref, ok := core.ParseYouTube(raw); ok {
		if ref.List != "" {
			return "", "playlist de YouTube", nil
		}
		return "", "video de YouTube", nil
	}
	slug, _, err = masterdev.NormalizeURL(raw)
	if err != nil {
		return "", "", fmt.Errorf("URL no soportada (master.dev o YouTube): %s", raw)
	}
	return slug, slug, nil
}

var reSlug = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ErrExists is returned (wrapped) when the course already has a note.
var ErrExists = errors.New("ya existe")

// Prepare fetches the course and builds its note in dir, without writing
// it. slug overrides the source's slug ("" = keep). It fails if the note
// already exists.
func Prepare(dir, raw, slug, today string, fetch Func) (*core.Note, *core.Imported, error) {
	known, _, err := Check(raw)
	if err != nil {
		return nil, nil, err
	}
	if slug != "" && !reSlug.MatchString(slug) {
		return nil, nil, fmt.Errorf("slug inválido %q (minúsculas, números y guiones)", slug)
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return nil, nil, fmt.Errorf("no existe la carpeta de cursos %s", dir)
	}
	exists := func(s string) error {
		if _, err := os.Stat(filepath.Join(dir, s+".md")); err == nil {
			return fmt.Errorf("%w %s.md", ErrExists, s)
		}
		return nil
	}
	if s := first(slug, known); s != "" {
		if err := exists(s); err != nil {
			return nil, nil, err
		}
	}
	res, err := fetch(raw)
	if err != nil {
		return nil, nil, err
	}
	if slug != "" {
		res.Course.Slug = slug
	}
	if res.Course.Slug == "" {
		return nil, nil, fmt.Errorf("el curso importado no tiene slug")
	}
	if err := exists(res.Course.Slug); err != nil {
		return nil, nil, err
	}
	n, err := core.NewNote(res.Course, today)
	if err != nil {
		return nil, nil, err
	}
	n.Path = filepath.Join(dir, res.Course.Slug+".md")
	return n, res, nil
}

func first(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
