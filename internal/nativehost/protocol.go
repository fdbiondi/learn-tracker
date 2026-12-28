// Package nativehost implements the Chrome Native Messaging host used by the
// extension (F2). Chrome starts "learn native-host" for each message, writes
// one length-prefixed JSON request to stdin and reads the response from
// stdout; nothing else may be written to stdout.
package nativehost

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Name is the host name registered with Chrome.
const Name = "dev.fdbiondi.learn"

// ExtensionID is the ID of the unpacked extension (fixed by the "key" in
// extension/manifest.json).
const ExtensionID = "jkdbbiaamjgnmcjlionmkepmkhngjnbd"

const (
	maxRequest  = 1 << 20 // Chrome allows 64 MiB; our requests are small
	maxResponse = 1 << 20 // Chrome's limit for host → extension
)

// Request is a message from the extension (protocol v1).
type Request struct {
	V           int           `json:"v"`
	Op          string        `json:"op"` // status | mark | session_start | session_end | import
	CourseURL   string        `json:"course_url"`
	LessonURL   string        `json:"lesson_url,omitempty"`
	To          bool          `json:"to,omitempty"`
	AtSec       *int          `json:"at_sec,omitempty"`
	Undo        bool          `json:"undo,omitempty"`
	IfUnwatched bool          `json:"if_unwatched,omitempty"` // automatic position save: skip watched lessons
	Session     *Session      `json:"session,omitempty"`
	Time        string        `json:"time,omitempty"` // HH:MM, end of the live session line
	Course      *PlayerCourse `json:"course,omitempty"`
}

// Session identifies the live "ext" session line.
type Session struct {
	Date  string `json:"date"`
	Start string `json:"start"`
}

// PlayerCourse is the structure read from the player sidebar (import).
type PlayerCourse struct {
	URL      string          `json:"url"`
	Title    string          `json:"title"`
	Teacher  string          `json:"teacher"`
	Cover    string          `json:"cover"`
	Chapters []PlayerChapter `json:"chapters"`
}

// PlayerChapter is a chapter of the player sidebar.
type PlayerChapter struct {
	Title   string         `json:"title"`
	DurSec  int            `json:"dur_sec"` // -1 = unknown
	Lessons []PlayerLesson `json:"lessons"`
}

// PlayerLesson is a lesson of the player sidebar.
type PlayerLesson struct {
	Title  string `json:"title"`
	URL    string `json:"url"`
	DurSec int    `json:"dur_sec"`
}

// Response is the answer to a Request.
type Response struct {
	OK      bool        `json:"ok"`
	Error   string      `json:"error,omitempty"`
	Warning string      `json:"warning,omitempty"`
	Config  *ConfigView `json:"config,omitempty"`
	Course  *CourseView `json:"course,omitempty"`
	Items   []string    `json:"items,omitempty"`
	Written string      `json:"written,omitempty"` // path relative to the vault
}

// ConfigView is the part of config.toml the extension uses (D3).
type ConfigView struct {
	AutoMark      bool `json:"auto_mark"`
	DoneThreshold int  `json:"done_threshold"`
}

// CourseView is a course note as the popup shows it.
type CourseView struct {
	Slug       string       `json:"slug"`
	Title      string       `json:"title"`
	URL        string       `json:"url"` // the note's url (canonical course URL)
	Status     string       `json:"status"`
	Path       string       `json:"path"`
	HasLessons bool         `json:"has_lessons"`
	Current    int          `json:"current"` // lesson number, 0 = none
	Progress   int          `json:"progress"`
	Lessons    []LessonView `json:"lessons"`
}

// LessonView is a lesson of a CourseView.
type LessonView struct {
	Num     int    `json:"num"`
	Title   string `json:"title"`
	URL     string `json:"url"`
	Chapter string `json:"chapter"`
	DurSec  int    `json:"dur_sec"`
	State   string `json:"state"` // pending | started | watched
	PosSec  int    `json:"pos_sec"`
}

// ReadMessage reads one length-prefixed message (io.EOF when stdin closes).
func ReadMessage(r io.Reader) ([]byte, error) {
	var size uint32
	if err := binary.Read(r, binary.NativeEndian, &size); err != nil {
		return nil, err
	}
	if size > maxRequest {
		return nil, fmt.Errorf("mensaje demasiado grande: %d bytes", size)
	}
	buf := make([]byte, size)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// WriteMessage writes v as one length-prefixed JSON message.
func WriteMessage(w io.Writer, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(b) > maxResponse {
		b, _ = json.Marshal(Response{Error: "respuesta demasiado grande"})
	}
	if err := binary.Write(w, binary.NativeEndian, uint32(len(b))); err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}

// Serve answers messages until stdin is closed.
func Serve(r io.Reader, w io.Writer, h *Handler) error {
	for {
		msg, err := ReadMessage(r)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		var req Request
		var resp Response
		if err := json.Unmarshal(msg, &req); err != nil {
			resp = Response{Error: "JSON inválido: " + err.Error()}
		} else {
			resp = h.Handle(req)
		}
		if err := WriteMessage(w, resp); err != nil {
			return err
		}
	}
}
