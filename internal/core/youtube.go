package core

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Imported is the result of importing a course from any source. NoLessons
// is true for master.dev landings (chapters only, approximate durations);
// Warning is an optional note for the user (e.g. skipped private videos).
type Imported struct {
	Course    CourseInfo
	NoLessons bool
	Warning   string
}

// YouTubeRef is what a YouTube URL points to. List is empty for a plain
// video; automatic mixes (list=RD…) are dropped, so they count as video.
// T is the start second (&t=), 0 if absent.
type YouTubeRef struct {
	Video string
	List  string
	T     int
}

var (
	reYTID  = regexp.MustCompile(`^[A-Za-z0-9_-]{6,}$`)
	reYTDur = regexp.MustCompile(`^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s?)?$`)
)

// ParseYouTube reports whether raw is a YouTube URL (youtube.com, www., m.,
// youtu.be) and what it points to: /watch?v=, /playlist?list=, youtu.be/ID.
// ok is false for other hosts or YouTube URLs without a video or list.
func ParseYouTube(raw string) (ref YouTubeRef, ok bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ref, false
	}
	host := strings.ToLower(u.Host)
	q := u.Query()
	switch host {
	case "youtu.be":
		ref.Video = strings.Trim(u.Path, "/")
	case "youtube.com", "www.youtube.com", "m.youtube.com":
		switch strings.TrimSuffix(u.Path, "/") {
		case "/watch":
			ref.Video = q.Get("v")
		case "/playlist":
		default:
			return ref, false
		}
	default:
		return ref, false
	}
	if l := q.Get("list"); l != "" && !strings.HasPrefix(l, "RD") {
		ref.List = l
	}
	if ref.Video != "" && !reYTID.MatchString(ref.Video) {
		return YouTubeRef{}, false
	}
	if ref.List != "" && !reYTID.MatchString(ref.List) {
		return YouTubeRef{}, false
	}
	if ref.Video == "" && ref.List == "" {
		return ref, false
	}
	ref.T = parseYTTime(q.Get("t"))
	return ref, true
}

// parseYTTime reads "90", "90s", "1m30s", "1h2m3s" (0 if invalid).
func parseYTTime(s string) int {
	m := reYTDur.FindStringSubmatch(s)
	if s == "" || m == nil {
		return 0
	}
	n := func(x string) int { v, _ := strconv.Atoi(x); return v }
	return n(m[1])*3600 + n(m[2])*60 + n(m[3])
}

// YouTubeCourseURL is the canonical note url: the playlist if there is a
// list, else the video.
func YouTubeCourseURL(ref YouTubeRef) string {
	if ref.List != "" {
		return "https://www.youtube.com/playlist?list=" + ref.List
	}
	return "https://www.youtube.com/watch?v=" + ref.Video
}

// YouTubeLessonURL is a lesson link: the video, plus &t=Ns when t > 0.
func YouTubeLessonURL(video string, t int) string {
	u := "https://www.youtube.com/watch?v=" + video
	if t > 0 {
		u += "&t=" + strconv.Itoa(t) + "s"
	}
	return u
}
