package core

import (
	"fmt"
	"net/url"
	"strings"
)

// urlKey reduces a URL to its path without trailing slash ("/courses/x/y"),
// so absolute, relative, query and fragment variants compare equal.
func urlKey(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(u.Path, "/")
}

// FindByURL returns the course whose frontmatter url matches courseURL
// (compared by path).
func FindByURL(notes []*Note, courseURL string) (*Note, error) {
	if ref, ok := ParseYouTube(courseURL); ok {
		return findYouTube(notes, ref)
	}
	key := urlKey(courseURL)
	if key == "" {
		return nil, fmt.Errorf("URL de curso inválida: %q", courseURL)
	}
	for _, n := range notes {
		if urlKey(n.Front.Get("url")) == key {
			return n, nil
		}
	}
	return nil, ErrNotFound
}

// ErrNotFound is returned by FindByURL when no note has the URL.
var ErrNotFound = fmt.Errorf("no hay nota para este curso")

// LessonByURL returns the lesson whose link matches lessonURL (by path).
func (n *Note) LessonByURL(lessonURL string) (*Lesson, error) {
	if ref, ok := ParseYouTube(lessonURL); ok && ref.Video != "" {
		if l := n.youTubeLesson(ref); l != nil {
			return l, nil
		}
		return nil, fmt.Errorf("la nota no tiene la lección %s", lessonURL)
	}
	key := urlKey(lessonURL)
	for _, l := range n.Lessons() {
		if l.URL != "" && urlKey(l.URL) == key {
			return l, nil
		}
	}
	return nil, fmt.Errorf("la nota no tiene la lección %s", lessonURL)
}

// findYouTube finds the course of a YouTube page: the playlist note (list=),
// else the single-video note (v=), else the note that has the video as a
// lesson (a playlist video opened without list=).
func findYouTube(notes []*Note, ref YouTubeRef) (*Note, error) {
	refs := make([]YouTubeRef, len(notes))
	for i, n := range notes {
		refs[i], _ = ParseYouTube(n.Front.Get("url"))
	}
	if ref.List != "" {
		for i, n := range notes {
			if refs[i].List == ref.List {
				return n, nil
			}
		}
	}
	if ref.Video == "" {
		return nil, ErrNotFound
	}
	for i, n := range notes {
		if refs[i].List == "" && refs[i].Video == ref.Video {
			return n, nil
		}
	}
	for _, n := range notes {
		if n.youTubeLesson(ref) != nil {
			return n, nil
		}
	}
	return nil, ErrNotFound
}

// youTubeLesson returns the lesson of the same video that contains second
// ref.T: the one with the largest start (&t=) not after it. A playlist
// lesson (no &t=) starts at 0.
func (n *Note) youTubeLesson(ref YouTubeRef) *Lesson {
	var best *Lesson
	bestT := -1
	for _, l := range n.Lessons() {
		lr, ok := ParseYouTube(l.URL)
		if !ok || lr.Video != ref.Video || lr.T > ref.T || lr.T <= bestT {
			continue
		}
		best, bestT = l, lr.T
	}
	return best
}
