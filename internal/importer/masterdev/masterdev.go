// Package masterdev imports the public structure of a master.dev course
// (section 4): title, teacher, cover, topics, chapters and lessons. It never
// reads progress from the site and does not use any internal API.
package masterdev

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/fdbiondi/learning-tracker/internal/core"
)

const (
	Source = "master.dev"
	base   = "https://master.dev"
)

var reCoursePath = regexp.MustCompile(`^/courses/([a-z0-9][a-z0-9-]*)/?`)

// Result is an import result. NoLessons is true for pages that list only
// chapters (free-course landings); their durations are approximate.
type Result = core.Imported

// NormalizeURL validates a master.dev course URL and returns its slug and
// canonical URL (https://master.dev/courses/{slug}/). A lesson URL is
// accepted and reduced to the course.
func NormalizeURL(raw string) (slug, canonical string, err error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", "", err
	}
	host := strings.TrimPrefix(u.Host, "www.")
	m := reCoursePath.FindStringSubmatch(u.Path)
	if host != "master.dev" || m == nil {
		return "", "", fmt.Errorf("no es una URL de curso de master.dev: %s", raw)
	}
	return m[1], base + "/courses/" + m[1] + "/", nil
}

// Fetch downloads and parses the public course page.
func Fetch(rawURL string) (*Result, error) {
	return FetchProgress(rawURL, nil)
}

// FetchProgress is Fetch that calls onLessons (if not nil) after the page
// answered and before reading and parsing it.
func FetchProgress(rawURL string, onLessons func()) (*Result, error) {
	_, canonical, err := NormalizeURL(rawURL)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("GET", canonical, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "learn-cli/0.1")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", canonical, resp.StatusCode)
	}
	if onLessons != nil {
		onLessons()
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return nil, err
	}
	return Parse(body, canonical)
}

// Parse extracts the course from the page HTML.
func Parse(page []byte, rawURL string) (*Result, error) {
	slug, canonical, err := NormalizeURL(rawURL)
	if err != nil {
		return nil, err
	}
	doc, err := html.Parse(strings.NewReader(string(page)))
	if err != nil {
		return nil, err
	}
	ci := core.CourseInfo{Slug: slug, Source: Source, URL: canonical, Tags: []string{}}
	ci.Cover = metaProperty(doc, "og:image")
	ld := jsonLD(doc)
	ci.Title = ld.Name
	ci.Teacher = ld.Author.Name
	if ci.Cover == "" {
		ci.Cover = ld.Image
	}
	ci.Tags = topics(doc)

	res := &Result{}
	if groups := findAll(doc, hasClass("Course-Lesson-Group")); len(groups) > 0 {
		ci.Chapters, err = tableOfContents(doc)
		if err != nil {
			return nil, err
		}
	} else if items := findAll(doc, hasClass("course-item")); len(items) > 0 {
		res.NoLessons = true
		ci.Chapters, err = landingChapters(doc, items)
		if err != nil {
			return nil, err
		}
		if ci.Title == "" {
			ci.Title = landingTitle(doc)
		}
		if ci.Teacher == "" {
			if n := find(doc, hasClass("instructor-secondary")); n != nil {
				if s := find(n, isTag("strong")); s != nil {
					ci.Teacher = text(s)
				}
			}
		}
	} else {
		return nil, fmt.Errorf("la página no tiene la lista de capítulos (¿cambió el formato de master.dev?)")
	}
	if ci.Title == "" {
		return nil, fmt.Errorf("no se encontró el título del curso")
	}
	res.Course = ci
	return res, nil
}

type ldCourse struct {
	Type   string `json:"@type"`
	Name   string `json:"name"`
	Image  string `json:"image"`
	Author struct {
		Name string `json:"name"`
	} `json:"author"`
}

func jsonLD(doc *html.Node) ldCourse {
	for _, s := range findAll(doc, func(n *html.Node) bool {
		return isTag("script")(n) && attr(n, "type") == "application/ld+json"
	}) {
		var c ldCourse
		if json.Unmarshal([]byte(text(s)), &c) == nil && c.Type == "Course" {
			// The JSON-LD strings carry HTML entities ("&amp;").
			c.Name = html.UnescapeString(c.Name)
			c.Author.Name = html.UnescapeString(c.Author.Name)
			c.Image = html.UnescapeString(c.Image)
			return c
		}
	}
	return ldCourse{}
}

// tableOfContents reads Course-Lesson-Group headings and the
// Course-Lesson-List-Item entries that follow them, in document order.
func tableOfContents(doc *html.Node) ([]core.ChapterInfo, error) {
	var chapters []core.ChapterInfo
	var walkErr error
	walk(doc, func(n *html.Node) bool {
		switch {
		case hasClass("Course-Lesson-Group")(n):
			ch := core.ChapterInfo{Dur: -1}
			if h := find(n, isTag("h3")); h != nil {
				ch.Title = text(h)
			}
			if d := find(n, func(x *html.Node) bool { return attr(x, "data-group-duration") != "" }); d != nil {
				if sec, err := strconv.Atoi(attr(d, "data-group-duration")); err == nil {
					ch.Dur = sec
				}
			}
			chapters = append(chapters, ch)
			return false
		case hasClass("Course-Lesson-List-Item")(n):
			if len(chapters) == 0 {
				walkErr = fmt.Errorf("lección antes del primer capítulo")
				return false
			}
			l, err := lesson(n)
			if err != nil {
				walkErr = err
				return false
			}
			c := &chapters[len(chapters)-1]
			c.Lessons = append(c.Lessons, l)
			return false
		}
		return true
	})
	return chapters, walkErr
}

var reRange = regexp.MustCompile(`(\d+:\d{2}:\d{2})\s*-\s*(\d+:\d{2}:\d{2})`)

func lesson(n *html.Node) (core.LessonInfo, error) {
	var l core.LessonInfo
	title := find(n, hasClass("title"))
	if title == nil {
		return l, fmt.Errorf("lección sin título")
	}
	l.Title = text(title)
	if a := find(title, isTag("a")); a != nil {
		l.URL = absolute(attr(a, "href"))
	}
	l.Dur = -1
	if ts := find(n, hasClass("timestamp")); ts != nil {
		if m := reRange.FindStringSubmatch(text(ts)); m != nil {
			start, err1 := core.ParseDuration(m[1])
			end, err2 := core.ParseDuration(m[2])
			if err1 == nil && err2 == nil && end >= start {
				l.Dur = end - start
			}
		}
	}
	return l, nil
}

// landingChapters reads ".course-item" chapters of a free-course landing.
// Durations are rounded to the minute; the last chapter, which shows no
// duration of its own, gets the total minus the others (none if ≤ 0).
func landingChapters(doc *html.Node, items []*html.Node) ([]core.ChapterInfo, error) {
	var chapters []core.ChapterInfo
	sum, missing := 0, -1
	for i, it := range items {
		ch := core.ChapterInfo{Dur: -1}
		if t := find(it, hasClass("course-title")); t != nil {
			ch.Title = text(t)
		}
		if d := find(it, hasClass("course-duration")); d != nil {
			if sec, ok := parseWords(text(d)); ok {
				ch.Dur = sec
				sum += sec
			} else if missing < 0 {
				missing = i
			}
		}
		chapters = append(chapters, ch)
	}
	if missing >= 0 {
		if t := find(doc, hasClass("total-time-duration")); t != nil {
			if total, ok := parseWords(text(t)); ok && total-sum > 0 {
				chapters[missing].Dur = total - sum
			}
		}
	}
	return chapters, nil
}

var reTopic = regexp.MustCompile(`^/topics/[^/]+/?$`)

var reWords = regexp.MustCompile(`(\d+)\s*(hours?|minutes?|seconds?)`)

// parseWords parses "1 hour, 11 minutes" into seconds.
func parseWords(s string) (int, bool) {
	ms := reWords.FindAllStringSubmatch(s, -1)
	if len(ms) == 0 {
		return 0, false
	}
	sec := 0
	for _, m := range ms {
		n, _ := strconv.Atoi(m[1])
		switch m[2][0] {
		case 'h':
			sec += n * 3600
		case 'm':
			sec += n * 60
		default:
			sec += n
		}
	}
	return sec, true
}

// landingTitle turns "Free Claude Code Course" into "Claude Code".
func landingTitle(doc *html.Node) string {
	h := find(doc, isTag("h1"))
	if h == nil {
		return ""
	}
	t := text(h)
	t = strings.TrimPrefix(t, "Free ")
	t = strings.TrimSuffix(t, " Course")
	return strings.TrimSpace(t)
}

// topics returns the "Topics" links, lower-cased, spaces as dashes.
func topics(doc *html.Node) []string {
	tags := []string{}
	for _, a := range findAll(doc, func(n *html.Node) bool {
		return isTag("a")(n) && reTopic.MatchString(attr(n, "href"))
	}) {
		t := strings.Join(strings.Fields(strings.ToLower(text(a))), "-")
		if t != "" && !containsStr(tags, t) {
			tags = append(tags, t)
		}
	}
	return tags
}

func metaProperty(doc *html.Node, prop string) string {
	if n := find(doc, func(n *html.Node) bool { return isTag("meta")(n) && attr(n, "property") == prop }); n != nil {
		return attr(n, "content")
	}
	return ""
}

func absolute(href string) string {
	if strings.HasPrefix(href, "/") {
		return base + href
	}
	return href
}

// ── small DOM helpers ──

func walk(n *html.Node, f func(*html.Node) bool) {
	if !f(n) {
		return
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, f)
	}
}

func find(n *html.Node, pred func(*html.Node) bool) *html.Node {
	var out *html.Node
	walk(n, func(x *html.Node) bool {
		if out != nil {
			return false
		}
		if pred(x) {
			out = x
			return false
		}
		return true
	})
	return out
}

func findAll(n *html.Node, pred func(*html.Node) bool) []*html.Node {
	var out []*html.Node
	walk(n, func(x *html.Node) bool {
		if pred(x) {
			out = append(out, x)
		}
		return true
	})
	return out
}

func isTag(tag string) func(*html.Node) bool {
	return func(n *html.Node) bool { return n.Type == html.ElementNode && n.Data == tag }
}

func hasClass(class string) func(*html.Node) bool {
	return func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return false
		}
		for _, c := range strings.Fields(attr(n, "class")) {
			if c == class {
				return true
			}
		}
		return false
	}
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func text(n *html.Node) string {
	var b strings.Builder
	walk(n, func(x *html.Node) bool {
		if x.Type == html.TextNode {
			b.WriteString(x.Data)
		}
		return true
	})
	return strings.Join(strings.Fields(b.String()), " ")
}

func containsStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
