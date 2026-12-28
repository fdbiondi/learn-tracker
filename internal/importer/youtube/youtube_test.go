package youtube

import (
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/fdbiondi/learning-tracker/internal/core"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParsePlaylist(t *testing.T) {
	ref, _ := core.ParseYouTube("https://www.youtube.com/watch?v=vid0000003c&list=PLtest123456&index=3")
	res, err := Parse(fixture(t, "playlist.json"), ref)
	if err != nil {
		t.Fatal(err)
	}
	c := res.Course
	if c.Source != "youtube" || c.URL != "https://www.youtube.com/playlist?list=PLtest123456" || c.Slug != "rust-desde-cero-2026" ||
		c.Title != "Rust desde cero (2026)" || c.Teacher != "Canal Demo" || c.Cover != "https://i.ytimg.com/vi/vid0000001a/hqdefault.jpg" || len(c.Tags) != 0 {
		t.Errorf("course: %+v", c)
	}
	want := []core.ChapterInfo{{Title: "Rust desde cero (2026)", Dur: 427 + 1805, Lessons: []core.LessonInfo{
		{Title: "Intro - instalación", URL: "https://www.youtube.com/watch?v=vid0000001a", Dur: 427},
		{Title: "Ownership y borrowing", URL: "https://www.youtube.com/watch?v=vid0000003c", Dur: 1805},
	}}}
	if !reflect.DeepEqual(c.Chapters, want) {
		t.Errorf("chapters:\n%+v\nwant\n%+v", c.Chapters, want)
	}
	if !strings.Contains(res.Warning, "1 videos privados") {
		t.Errorf("warning: %q", res.Warning)
	}
}

func TestParseVideoChapters(t *testing.T) {
	ref, _ := core.ParseYouTube("https://youtu.be/longvid0001?t=120")
	res, err := Parse(fixture(t, "video_chapters.json"), ref)
	if err != nil {
		t.Fatal(err)
	}
	c := res.Course
	if c.URL != "https://www.youtube.com/watch?v=longvid0001" || c.Slug != "curso-de-go-completo" || c.Teacher != "Uploader Demo" ||
		c.Cover != "https://i.ytimg.com/vi/longvid0001/maxresdefault.jpg" {
		t.Errorf("course: %+v", c)
	}
	want := []core.LessonInfo{
		{Title: "Intro", URL: "https://www.youtube.com/watch?v=longvid0001", Dur: 95},
		{Title: "Tipos", URL: "https://www.youtube.com/watch?v=longvid0001&t=95s", Dur: 1705},
		{Title: "Concurrencia", URL: "https://www.youtube.com/watch?v=longvid0001&t=1800s", Dur: 1800},
	}
	if len(c.Chapters) != 1 || c.Chapters[0].Dur != 3600 || !reflect.DeepEqual(c.Chapters[0].Lessons, want) {
		t.Errorf("chapters: %+v", c.Chapters)
	}
	if res.Warning != "" {
		t.Errorf("warning: %q", res.Warning)
	}
}

func TestParseVideoNoChapters(t *testing.T) {
	ref, _ := core.ParseYouTube("https://www.youtube.com/watch?v=shortvid001")
	res, err := Parse(fixture(t, "video.json"), ref)
	if err != nil {
		t.Fatal(err)
	}
	c := res.Course
	want := []core.ChapterInfo{{Title: "¿Qué es un monad?", Dur: 755, Lessons: []core.LessonInfo{
		{Title: "¿Qué es un monad?", URL: "https://www.youtube.com/watch?v=shortvid001", Dur: 755}}}}
	if c.Slug != "que-es-un-monad" || !reflect.DeepEqual(c.Chapters, want) {
		t.Errorf("course: %+v", c)
	}
	n, err := core.NewNote(c, "2026-12-13")
	if err != nil {
		t.Fatal(err)
	}
	body := string(n.Bytes())
	for _, s := range []string{"source: youtube\n", "url: https://www.youtube.com/watch?v=shortvid001\n",
		"## 1 · ¿Qué es un monad? · 12:35\n", "- [ ] 01 [¿Qué es un monad?](https://www.youtube.com/watch?v=shortvid001) · 12:35\n",
		"lessons: 1\n"} {
		if !strings.Contains(body, s) {
			t.Errorf("note lacks %q:\n%s", s, body)
		}
	}
}

func TestParseErrors(t *testing.T) {
	ref, _ := core.ParseYouTube("https://www.youtube.com/playlist?list=PLtest123456")
	for _, data := range []string{`nope`, `{"title": ""}`, `{"title": "x", "entries": [{"id": "a", "title": "[Deleted video]"}]}`} {
		if _, err := Parse([]byte(data), ref); err == nil {
			t.Errorf("Parse(%s) should fail", data)
		}
	}
}

func TestFetchProgress(t *testing.T) {
	var events []string
	f := Fetcher{Bin: "/opt/yt-dlp", KeepLangs: []string{"es"}, Run: func(name string, args ...string) ([]byte, error) {
		if slices.Contains(args, "--playlist-items") {
			events = append(events, "lang")
			return []byte(`{"entries":[{"language":"es"}]}`), nil
		}
		events = append(events, "main")
		return fixture(t, "playlist.json"), nil
	}}
	n := 0
	if _, err := f.FetchProgress("https://www.youtube.com/playlist?list=PLtest123456", func() {
		n++
		events = append(events, "lessons")
	}); err != nil {
		t.Fatal(err)
	}
	if n != 1 || !slices.Equal(events, []string{"lang", "lessons", "main"}) {
		t.Errorf("calls=%d events=%v", n, events)
	}
	// A nil callback is fine, for playlists and for videos.
	if _, err := f.FetchProgress("https://www.youtube.com/playlist?list=PLtest123456", nil); err != nil {
		t.Fatal(err)
	}
	events, n = nil, 0
	f.Run = func(string, ...string) ([]byte, error) {
		events = append(events, "main")
		return fixture(t, "video.json"), nil
	}
	if _, err := f.FetchProgress("https://youtu.be/shortvid001", func() { n++; events = append(events, "lessons") }); err != nil {
		t.Fatal(err)
	}
	if n != 1 || !slices.Equal(events, []string{"lessons", "main"}) {
		t.Errorf("video: calls=%d events=%v", n, events)
	}
}

func TestFetch(t *testing.T) {
	var got []string
	f := Fetcher{Bin: "/opt/yt-dlp", Run: func(name string, args ...string) ([]byte, error) {
		got = append([]string{name}, args...)
		return fixture(t, "playlist.json"), nil
	}}
	if _, err := f.Fetch("https://www.youtube.com/watch?v=vid0000003c&list=PLtest123456"); err != nil {
		t.Fatal(err)
	}
	want := []string{"/opt/yt-dlp", "-J", "--no-warnings", "--skip-download", "--flat-playlist", "https://www.youtube.com/playlist?list=PLtest123456"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("args %v", got)
	}
	f.Run = func(name string, args ...string) ([]byte, error) {
		got = append([]string{name}, args...)
		return fixture(t, "video.json"), nil
	}
	if _, err := f.Fetch("https://www.youtube.com/watch?v=shortvid001&list=RDshortvid001"); err != nil {
		t.Fatal(err)
	}
	if got[4] != "--no-playlist" || got[5] != "https://www.youtube.com/watch?v=shortvid001" {
		t.Errorf("mix should import the video: %v", got)
	}
	f.Run = func(string, ...string) ([]byte, error) { return nil, errors.New("boom") }
	if _, err := f.Fetch("https://youtu.be/shortvid001"); err == nil || err.Error() != "boom" {
		t.Errorf("runner error: %v", err)
	}
	if _, err := f.Fetch("https://www.youtube.com/@canal"); err == nil {
		t.Error("channel URL should fail")
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := (Fetcher{}).Fetch("https://youtu.be/shortvid001"); err == nil || !strings.Contains(err.Error(), "pacman -S yt-dlp") {
		t.Errorf("missing yt-dlp: %v", err)
	}
}

func TestParseVideoDescChapters(t *testing.T) {
	ref, _ := core.ParseYouTube("https://www.youtube.com/watch?v=descvid0001")
	res, err := Parse(fixture(t, "video_desc.json"), ref)
	if err != nil {
		t.Fatal(err)
	}
	want := []core.LessonInfo{
		{Title: "Intro", URL: "https://www.youtube.com/watch?v=descvid0001", Dur: 600},
		{Title: "Tipos (básicos)", URL: "https://www.youtube.com/watch?v=descvid0001&t=600s", Dur: 930},
		{Title: "Punteros", URL: "https://www.youtube.com/watch?v=descvid0001&t=1530s", Dur: 1470},
		{Title: "Cierre", URL: "https://www.youtube.com/watch?v=descvid0001&t=3000s", Dur: 600},
	}
	if c := res.Course; len(c.Chapters) != 1 || c.Chapters[0].Dur != 3600 || !reflect.DeepEqual(c.Chapters[0].Lessons, want) {
		t.Errorf("chapters: %+v", c.Chapters)
	}
}

func TestDescChapters(t *testing.T) {
	for _, c := range []struct {
		desc  string
		total int
		n     int
	}{
		{"0:00 a\n1:00 b", 600, 2},
		{"0:00 a", 600, 0},                  // one entry
		{"1:00 a\n2:00 b", 600, 0},          // does not start at 0:00
		{"0:00 a\n2:00 b\n1:00 c", 600, 2},  // stops when it goes back
		{"0:00 a\n2:00 b\n12:00 c", 600, 2}, // stops past the end
		{"0:00 a\n1:00 b", -1, 0},           // unknown length
		{"sin índice", 600, 0},
	} {
		if got := descChapters(c.desc, c.total); len(got) != c.n {
			t.Errorf("descChapters(%q) = %+v, want %d", c.desc, got, c.n)
		}
	}
}

func TestFetchPlaylistLang(t *testing.T) {
	probe := func(lang string, err error) (Runner, *[]string) {
		var got []string
		return func(name string, args ...string) ([]byte, error) {
			if slices.Contains(args, "--playlist-items") {
				if err != nil {
					return nil, err
				}
				return []byte(`{"entries": [{"id": "vid0000001a", "language": "` + lang + `"}]}`), nil
			}
			got = args
			return fixture(t, "playlist.json"), nil
		}, &got
	}
	for _, c := range []struct {
		keep []string
		lang string
		orig string
		err  error
		want string // lang= passed ("" = none)
	}{
		{[]string{"es", "en"}, "es", "en", nil, "en"},
		{[]string{"es", "en"}, "es", "es-419", nil, "es-419"},
		{[]string{"es", "en"}, "es", "pt", nil, "es"},
		{[]string{"es", "en"}, "en", "", nil, "en"},
		{[]string{"es", "en"}, "es", "", errors.New("boom"), "es"},
		{nil, "es", "pt", nil, "es"},
		{[]string{"es"}, "", "pt", nil, ""},
		{nil, "", "", nil, ""},
	} {
		run, got := probe(c.orig, c.err)
		f := Fetcher{Bin: "/opt/yt-dlp", KeepLangs: c.keep, Lang: c.lang, Run: run}
		if _, err := f.Fetch("https://www.youtube.com/playlist?list=PLtest123456"); err != nil {
			t.Fatal(err)
		}
		lang := ""
		if i := slices.Index(*got, "--extractor-args"); i >= 0 {
			lang = strings.TrimPrefix((*got)[i+1], "youtube:lang=")
		}
		if lang != c.want || (*got)[len(*got)-1] != "https://www.youtube.com/playlist?list=PLtest123456" {
			t.Errorf("%+v: args %v", c, *got)
		}
	}
	// A single video keeps its original title: no probe, no lang=.
	var calls [][]string
	f := Fetcher{Bin: "/opt/yt-dlp", KeepLangs: []string{"es"}, Lang: "es", Run: func(name string, args ...string) ([]byte, error) {
		calls = append(calls, args)
		return fixture(t, "video.json"), nil
	}}
	if _, err := f.Fetch("https://youtu.be/shortvid001"); err != nil || len(calls) != 1 || slices.Contains(calls[0], "--extractor-args") {
		t.Errorf("video: %v %v", err, calls)
	}
}

// A language code yt-dlp rejects is retried with its base, then with Lang;
// any other error is returned at once.
func TestFetchPlaylistLangRetry(t *testing.T) {
	for _, c := range []struct {
		orig      string
		supported []string
		fail      string // error for unsupported codes
		want      []string
		ok        bool
	}{
		{"en-US", []string{"en", "es"}, "Unsupported language code: x", []string{"en-US", "en"}, true},
		{"es-419", []string{"es-419", "es"}, "Unsupported language code: x", []string{"es-419"}, true},
		{"en-US", []string{"es"}, "Unsupported language code: x", []string{"en-US", "en", "es"}, true},
		{"en-US", nil, "Unsupported language code: x", []string{"en-US", "en", "es"}, false},
		{"en-US", nil, "HTTP Error 404", []string{"en-US"}, false},
	} {
		var got []string
		f := Fetcher{Bin: "/opt/yt-dlp", KeepLangs: []string{"es", "en"}, Lang: "es", Run: func(name string, args ...string) ([]byte, error) {
			if slices.Contains(args, "--playlist-items") {
				return []byte(`{"entries": [{"id": "vid0000001a", "language": "` + c.orig + `"}]}`), nil
			}
			lang := strings.TrimPrefix(args[slices.Index(args, "--extractor-args")+1], "youtube:lang=")
			got = append(got, lang)
			if !slices.Contains(c.supported, lang) {
				return nil, errors.New(c.fail)
			}
			return fixture(t, "playlist.json"), nil
		}}
		_, err := f.Fetch("https://www.youtube.com/playlist?list=PLtest123456")
		if (err == nil) != c.ok || !slices.Equal(got, c.want) {
			t.Errorf("%+v: tried %v, err %v", c, got, err)
		}
	}
}

func TestSlug(t *testing.T) {
	for _, c := range [][3]string{
		{"Árboles & Grafos: Introducción", "x", "arboles-grafos-introduccion"},
		{"   ", "AbC123", "yt-abc123"},
		{"日本語", "PLx", "yt-plx"},
		{strings.Repeat("palabra ", 12), "x", "palabra-palabra-palabra-palabra-palabra-palabra-palabra"},
	} {
		if got := Slug(c[0], c[1]); got != c[2] {
			t.Errorf("Slug(%q) = %q, want %q", c[0], got, c[2])
		}
	}
}
