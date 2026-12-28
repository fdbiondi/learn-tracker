package masterdev

import (
	"os"
	"reflect"
	"testing"

	"github.com/fdbiondi/learning-tracker/internal/core"
)

func TestNormalizeURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://master.dev/courses/kubernetes/":              "kubernetes",
		"https://master.dev/courses/kubernetes":               "kubernetes",
		"https://www.master.dev/courses/claude-code/setup/":   "claude-code",
		"https://master.dev/courses/kubernetes/?quiz-mode=on": "kubernetes",
	} {
		slug, canonical, err := NormalizeURL(in)
		if err != nil || slug != want || canonical != "https://master.dev/courses/"+want+"/" {
			t.Errorf("%s -> %q %q %v", in, slug, canonical, err)
		}
	}
	for _, bad := range []string{"https://example.com/courses/x/", "https://master.dev/learn/devops/", "nope"} {
		if _, _, err := NormalizeURL(bad); err == nil {
			t.Errorf("%s should fail", bad)
		}
	}
}

func TestParseCourse(t *testing.T) {
	page, _ := os.ReadFile("testdata/course.html")
	r, err := Parse(page, "https://master.dev/courses/demo/")
	if err != nil {
		t.Fatal(err)
	}
	c := r.Course
	if r.NoLessons || c.Slug != "demo" || c.Title != "Demo & Synthetic Course" || c.Teacher != "Grace Hopper" ||
		c.Cover != "https://cdn.example.com/demo/posterframe.jpg" || c.Source != "master.dev" {
		t.Errorf("meta = %+v", c)
	}
	if !reflect.DeepEqual(c.Tags, []string{"devops", "machine-learning"}) {
		t.Errorf("tags = %v", c.Tags)
	}
	want := []core.ChapterInfo{
		{Title: "Introduction", Dur: 407, Lessons: []core.LessonInfo{{Title: "Introduction", URL: "https://master.dev/courses/demo/introduction/", Dur: 407}}},
		{Title: "Getting Started & More", Dur: 4279, Lessons: []core.LessonInfo{
			{Title: "The Loop", URL: "https://master.dev/courses/demo/the-loop/", Dur: 499},
			{Title: "Long One", URL: "https://master.dev/courses/demo/long-one/", Dur: 3780},
		}},
	}
	if !reflect.DeepEqual(c.Chapters, want) {
		t.Errorf("chapters = %+v", c.Chapters)
	}
}

func TestParseLanding(t *testing.T) {
	page, _ := os.ReadFile("testdata/landing.html")
	r, err := Parse(page, "https://master.dev/courses/synthetic-tool/")
	if err != nil {
		t.Fatal(err)
	}
	c := r.Course
	if !r.NoLessons || c.Title != "Synthetic Tool" || c.Teacher != "Ada Lovelace" || len(c.Tags) != 0 {
		t.Errorf("meta = %+v", c)
	}
	want := []core.ChapterInfo{
		{Title: "Introduction", Dur: 960},
		{Title: "Permissions & Hooks", Dur: 4260},
		{Title: "Wrapping Up", Dur: 1740}, // 1:56 − 16 − 1:11 = 29 min
	}
	if !reflect.DeepEqual(c.Chapters, want) {
		t.Errorf("chapters = %+v", c.Chapters)
	}
}

func TestParseUnknown(t *testing.T) {
	if _, err := Parse([]byte("<html><body>nothing</body></html>"), "https://master.dev/courses/x/"); err == nil {
		t.Error("should fail")
	}
}
