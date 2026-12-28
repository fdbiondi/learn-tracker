// Package youtube imports a YouTube course with yt-dlp (an external binary
// the user installs): a playlist becomes one chapter with a lesson per
// video; a video becomes one chapter whose lessons are the video chapters
// (links with &t=Ns), or a single lesson if it has none.
package youtube

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/fdbiondi/learning-tracker/internal/core"
)

// Source is the note's source.
const Source = "youtube"

// InstallHelp is shown when yt-dlp is missing.
const InstallHelp = `no se encontró yt-dlp. Instalalo con una de estas opciones:
  - paquete de la distro (Manjaro/Arch: sudo pacman -S yt-dlp)
  - pipx install yt-dlp
  - binario oficial: https://github.com/yt-dlp/yt-dlp/releases (yt-dlp_linux)
o poné su ruta en ~/.config/learn/config.toml: yt_dlp = "/ruta/a/yt-dlp"`

// Runner runs a command and returns its stdout (replaced in tests).
type Runner func(name string, args ...string) ([]byte, error)

// Fetcher imports courses with yt-dlp. Bin is the configured path ("" =
// look up yt-dlp in PATH). Playlist titles come in the language YouTube
// picks: if the original language of the playlist (that of its first video)
// is in KeepLangs they are kept in it, else they are translated to Lang
// ("" = YouTube's default). A single video always keeps its original title.
type Fetcher struct {
	Bin       string
	KeepLangs []string
	Lang      string
	Run       Runner
}

// Fetch imports the playlist or video of rawURL.
func (f Fetcher) Fetch(rawURL string) (*core.Imported, error) {
	return f.FetchProgress(rawURL, nil)
}

// FetchProgress is Fetch that calls onLessons (if not nil) once the source
// was queried and before the main yt-dlp call that reads the lessons.
func (f Fetcher) FetchProgress(rawURL string, onLessons func()) (*core.Imported, error) {
	ref, ok := core.ParseYouTube(rawURL)
	if !ok {
		return nil, fmt.Errorf("no es una URL de playlist o video de YouTube: %s", rawURL)
	}
	bin := f.Bin
	if bin == "" {
		p, err := exec.LookPath("yt-dlp")
		if err != nil {
			return nil, errors.New(InstallHelp)
		}
		bin = p
	}
	run := f.Run
	if run == nil {
		run = execRun
	}
	args := []string{"-J", "--no-warnings", "--skip-download"}
	url := core.YouTubeCourseURL(ref)
	var out []byte
	var err error
	if ref.List != "" {
		out, err = f.fetchPlaylist(run, bin, append(args, "--flat-playlist"), url, onLessons)
	} else {
		if onLessons != nil {
			onLessons()
		}
		out, err = run(bin, append(args, "--no-playlist", url)...)
	}
	if err != nil {
		return nil, err
	}
	return Parse(out, ref)
}

// fetchPlaylist runs yt-dlp with the playlist's language. Videos can declare
// a code yt-dlp rejects as lang= (en-US): then it retries with the base
// language (en) and last with f.Lang.
func (f Fetcher) fetchPlaylist(run Runner, bin string, args []string, url string, onLessons func()) ([]byte, error) {
	lang := f.playlistLang(run, bin, url)
	if onLessons != nil {
		onLessons()
	}
	var out []byte
	var err error
	for _, l := range slices.Compact([]string{lang, baseLang(lang), f.Lang}) {
		a := slices.Clone(args)
		if l != "" {
			a = append(a, "--extractor-args", "youtube:lang="+l)
		}
		out, err = run(bin, append(a, url)...)
		if err == nil || !strings.Contains(err.Error(), "Unsupported language code") {
			break
		}
	}
	return out, err
}

// playlistLang is the lang= for a playlist's titles: its original language
// if kept, else f.Lang. The original language is that of the first video
// (one extra yt-dlp call); if unknown, f.Lang.
func (f Fetcher) playlistLang(run Runner, bin, playlistURL string) string {
	if len(f.KeepLangs) == 0 {
		return f.Lang
	}
	out, err := run(bin, "-J", "--no-warnings", "--skip-download", "--ignore-errors", "--playlist-items", "1", playlistURL)
	if err != nil {
		return f.Lang
	}
	var in struct {
		Entries []struct {
			Language string `json:"language"`
		} `json:"entries"`
	}
	if json.Unmarshal(out, &in) != nil || len(in.Entries) == 0 {
		return f.Lang
	}
	orig := in.Entries[0].Language
	if orig != "" && slices.ContainsFunc(f.KeepLangs, func(k string) bool { return sameLang(k, orig) }) {
		return orig
	}
	return f.Lang
}

// sameLang compares language codes by their base: "es" matches "es-419".
func sameLang(a, b string) bool {
	return strings.EqualFold(baseLang(a), baseLang(b))
}

// baseLang is a language code without its region: "en-US" = "en".
func baseLang(s string) string {
	s, _, _ = strings.Cut(s, "-")
	return s
}

func execRun(name string, args ...string) ([]byte, error) {
	var stderr bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.Error
		if errors.As(err, &ee) {
			return nil, fmt.Errorf("%v\n%s", err, InstallHelp)
		}
		msg := strings.TrimSpace(stderr.String())
		if i := strings.LastIndex(msg, "\n"); i >= 0 {
			msg = msg[i+1:]
		}
		return nil, fmt.Errorf("yt-dlp: %v: %s", err, msg)
	}
	return out, nil
}

type info struct {
	Type       string      `json:"_type"`
	ID         string      `json:"id"`
	Title      string      `json:"title"`
	Channel    string      `json:"channel"`
	Uploader   string      `json:"uploader"`
	Duration   *float64    `json:"duration"`
	Thumbnail  string      `json:"thumbnail"`
	Thumbnails []thumbnail `json:"thumbnails"`
	Chapters   []chapter   `json:"chapters"`
	Desc       string      `json:"description"`
	Entries    []info      `json:"entries"`
}

type thumbnail struct {
	URL string `json:"url"`
}

type chapter struct {
	Start float64 `json:"start_time"`
	End   float64 `json:"end_time"`
	Title string  `json:"title"`
}

// unavailable entries of a flat playlist.
var unavailable = map[string]bool{"[Private video]": true, "[Deleted video]": true}

// Parse builds the course from yt-dlp's JSON (-J).
func Parse(data []byte, ref core.YouTubeRef) (*core.Imported, error) {
	var in info
	if err := json.Unmarshal(data, &in); err != nil {
		return nil, fmt.Errorf("JSON de yt-dlp inválido: %w", err)
	}
	if in.Title == "" {
		return nil, fmt.Errorf("yt-dlp no devolvió título")
	}
	res := &core.Imported{}
	ci := core.CourseInfo{
		Source: Source, URL: core.YouTubeCourseURL(ref), Title: clean(in.Title),
		Teacher: clean(first(in.Channel, in.Uploader)), Tags: []string{},
	}
	var lessons []core.LessonInfo
	if ref.List != "" {
		skipped, firstID := 0, ""
		for _, e := range in.Entries {
			if e.ID == "" || unavailable[e.Title] {
				skipped++
				continue
			}
			if firstID == "" {
				firstID = e.ID
			}
			lessons = append(lessons, core.LessonInfo{Title: clean(e.Title), URL: core.YouTubeLessonURL(e.ID, 0), Dur: seconds(e.Duration)})
		}
		if len(lessons) == 0 {
			return nil, fmt.Errorf("la playlist no tiene videos disponibles")
		}
		if skipped > 0 {
			res.Warning = fmt.Sprintf("se omitieron %d videos privados o borrados", skipped)
		}
		ci.Cover = "https://i.ytimg.com/vi/" + firstID + "/hqdefault.jpg"
		ci.Slug = Slug(in.Title, ref.List)
	} else {
		id := first(in.ID, ref.Video)
		total := seconds(in.Duration)
		if len(in.Chapters) == 0 {
			in.Chapters = descChapters(in.Desc, total)
		}
		for i, c := range in.Chapters {
			start, end := round(c.Start), round(c.End)
			if i+1 < len(in.Chapters) {
				end = round(in.Chapters[i+1].Start)
			} else if total >= 0 && end <= start {
				end = total
			}
			lessons = append(lessons, core.LessonInfo{Title: clean(c.Title), URL: core.YouTubeLessonURL(id, start), Dur: end - start})
		}
		if len(lessons) == 0 {
			lessons = []core.LessonInfo{{Title: ci.Title, URL: core.YouTubeLessonURL(id, 0), Dur: total}}
		}
		ci.Cover = in.Thumbnail
		if ci.Cover == "" && len(in.Thumbnails) > 0 {
			ci.Cover = in.Thumbnails[len(in.Thumbnails)-1].URL
		}
		ci.Slug = Slug(in.Title, id)
	}
	ch := core.ChapterInfo{Title: ci.Title, Lessons: lessons}
	for _, l := range lessons {
		if l.Dur < 0 {
			ch.Dur = -1
			break
		}
		ch.Dur += l.Dur
	}
	ci.Chapters = []core.ChapterInfo{ch}
	res.Course = ci
	return res, nil
}

// reDescTime is a description line that starts with a timestamp (after an
// optional bullet): "- 01:57:40 Lecture 1 - C", "(2:05) Tipos".
var reDescTime = regexp.MustCompile(`^\s*(?:[-*•▶►]\s*)?\(?((?:\d{1,2}:)?\d{1,2}:\d{2})\)?\s*(?:[-–—:|]\s*)?(\S.*)$`)

// descChapters reads the chapter index of a video description, used when
// yt-dlp has no chapters: the run of timestamped lines that starts at 0:00
// and keeps increasing, under the video's length total. Fewer than two
// entries, or an unknown length, = none.
func descChapters(desc string, total int) []chapter {
	if total <= 0 {
		return nil
	}
	var out []chapter
	for _, line := range strings.Split(desc, "\n") {
		m := reDescTime.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		t := clock(m[1])
		if len(out) == 0 {
			if t == 0 {
				out = append(out, chapter{Start: 0, Title: m[2]})
			}
			continue
		}
		if float64(t) <= out[len(out)-1].Start || t >= total {
			break
		}
		out = append(out, chapter{Start: float64(t), Title: m[2]})
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

// clock reads "m:ss" or "h:mm:ss" as seconds.
func clock(s string) int {
	n := 0
	for _, p := range strings.Split(s, ":") {
		v, _ := strconv.Atoi(p)
		n = n*60 + v
	}
	return n
}

func seconds(d *float64) int {
	if d == nil {
		return -1
	}
	return round(*d)
}

func round(f float64) int { return int(math.Round(f)) }

func first(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// clean makes a title safe inside a lesson line "- [ ] 01 [title](url)":
// one line, no square brackets, no " · " separator.
func clean(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.NewReplacer("[", "(", "]", ")", " · ", " - ").Replace(s)
	return s
}

// Slug turns a title into a file name: lowercase ASCII, accents removed,
// words joined by "-", at most 60 characters (cut at a word). An empty
// result falls back to "yt-<id>".
func Slug(title, id string) string {
	var b strings.Builder
	dash := false
	for _, r := range norm.NFD.String(strings.ToLower(title)) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		default:
			dash = true
		}
	}
	s := b.String()
	if len(s) > 60 {
		s = s[:60]
		if i := strings.LastIndex(s, "-"); i > 0 {
			s = s[:i]
		}
	}
	if s == "" {
		return "yt-" + strings.ToLower(id)
	}
	return s
}
