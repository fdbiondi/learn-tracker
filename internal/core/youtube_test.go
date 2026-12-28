package core

import "testing"

func TestParseYouTube(t *testing.T) {
	for _, c := range []struct {
		url string
		ok  bool
		ref YouTubeRef
	}{
		{"https://www.youtube.com/watch?v=abcdefghijk", true, YouTubeRef{Video: "abcdefghijk"}},
		{"https://youtube.com/watch?v=abcdefghijk&list=PLlist0001&index=2&t=1m30s", true, YouTubeRef{Video: "abcdefghijk", List: "PLlist0001", T: 90}},
		{"https://m.youtube.com/playlist?list=PLlist0001", true, YouTubeRef{List: "PLlist0001"}},
		{"https://youtu.be/abcdefghijk?t=42", true, YouTubeRef{Video: "abcdefghijk", T: 42}},
		{"https://www.youtube.com/watch?v=abcdefghijk&list=RDabcdefghijk", true, YouTubeRef{Video: "abcdefghijk"}},
		{"https://www.youtube.com/playlist?list=RDabcdefghijk", false, YouTubeRef{}},
		{"https://www.youtube.com/@canal", false, YouTubeRef{}},
		{"https://www.youtube.com/watch?v=bad id", false, YouTubeRef{}},
		{"https://master.dev/courses/x/", false, YouTubeRef{}},
	} {
		ref, ok := ParseYouTube(c.url)
		if ok != c.ok || (ok && ref != c.ref) {
			t.Errorf("ParseYouTube(%q) = %+v, %v", c.url, ref, ok)
		}
	}
	if got := YouTubeCourseURL(YouTubeRef{Video: "v", List: "PL"}); got != "https://www.youtube.com/playlist?list=PL" {
		t.Error(got)
	}
	if got := YouTubeLessonURL("abc", 95); got != "https://www.youtube.com/watch?v=abc&t=95s" {
		t.Error(got)
	}
}

func ytNote(t *testing.T, url string, lessons ...string) *Note {
	t.Helper()
	body := "---\ntype: course\nsource: youtube\nurl: " + url + "\ntitle: X\nstatus: in-progress\n---\n\n## 1 · X\n"
	for i, l := range lessons {
		body += "- [ ] 0" + string(rune('1'+i)) + " [L](" + l + ") · 1:00\n"
	}
	n, err := ParseNote([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestFindYouTube(t *testing.T) {
	playlist := ytNote(t, "https://www.youtube.com/playlist?list=PLlist0001",
		"https://www.youtube.com/watch?v=vid0000001a", "https://www.youtube.com/watch?v=vid0000002b")
	video := ytNote(t, "https://www.youtube.com/watch?v=longvid0001",
		"https://www.youtube.com/watch?v=longvid0001", "https://www.youtube.com/watch?v=longvid0001&t=95s", "https://www.youtube.com/watch?v=longvid0001&t=1800s")
	notes := []*Note{video, playlist}
	for _, c := range []struct {
		url  string
		want *Note
	}{
		{"https://www.youtube.com/watch?v=vid0000002b&list=PLlist0001&index=2", playlist},
		{"https://www.youtube.com/watch?v=vid0000002b", playlist},
		{"https://www.youtube.com/watch?v=longvid0001&t=200s", video},
		{"https://www.youtube.com/watch?v=longvid0001&list=PLother0001", video},
		{"https://www.youtube.com/watch?v=unknown0001", nil},
		{"https://www.youtube.com/playlist?list=PLother0001", nil},
	} {
		got, err := FindByURL(notes, c.url)
		if got != c.want || (c.want == nil && err != ErrNotFound) {
			t.Errorf("FindByURL(%q) = %v, %v", c.url, got, err)
		}
	}
	for url, want := range map[string]int{
		"https://www.youtube.com/watch?v=longvid0001":            1,
		"https://www.youtube.com/watch?v=longvid0001&t=95s":      2,
		"https://www.youtube.com/watch?v=longvid0001&t=1799":     2,
		"https://youtu.be/longvid0001?t=2000":                    3,
		"https://www.youtube.com/watch?v=longvid0001&list=PLx01": 1,
	} {
		l, err := video.LessonByURL(url)
		if err != nil || l.Num != want {
			t.Errorf("LessonByURL(%q) = %v, %v; want L%d", url, l, err, want)
		}
	}
	if l, err := playlist.LessonByURL("https://www.youtube.com/watch?v=vid0000002b&list=PLlist0001&t=30s"); err != nil || l.Num != 2 {
		t.Errorf("playlist lesson: %v %v", l, err)
	}
	if _, err := playlist.LessonByURL("https://www.youtube.com/watch?v=unknown0001"); err == nil {
		t.Error("unknown video should fail")
	}
}
