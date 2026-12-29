package cli

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/fdbiondi/learning-tracker/internal/importer"
)

// isTerminal reports whether w is a terminal (replaced in tests).
var isTerminal = func(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// stdinIsTerminal reports whether r is an interactive terminal (replaced in tests).
var stdinIsTerminal = func(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

const clearLine = "\r\x1b[K"

// spinner shows the current stage with an activity indicator on one line.
type spinner struct {
	w     io.Writer
	mu    sync.Mutex
	stage importer.Stage
	frame int
	stop  chan struct{}
	done  chan struct{}
	once  sync.Once
}

func newSpinner(w io.Writer) *spinner {
	s := &spinner{w: w, stop: make(chan struct{}), done: make(chan struct{})}
	go s.run()
	return s
}

// Set changes the stage shown.
func (s *spinner) Set(st importer.Stage) {
	s.mu.Lock()
	s.stage = st
	s.draw()
	s.mu.Unlock()
}

// draw writes the line; the caller holds s.mu.
func (s *spinner) draw() {
	if s.stage == 0 {
		return
	}
	fmt.Fprintf(s.w, "%s%s %s…", clearLine, spinnerFrames[s.frame%len(spinnerFrames)], s.stage)
}

func (s *spinner) run() {
	defer close(s.done)
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-t.C:
			s.mu.Lock()
			s.frame++
			s.draw()
			s.mu.Unlock()
		}
	}
}

// Stop ends the animation and clears the line. It is idempotent.
func (s *spinner) Stop() {
	s.once.Do(func() {
		close(s.stop)
		<-s.done
		s.mu.Lock()
		s.stage = 0
		fmt.Fprint(s.w, clearLine)
		s.mu.Unlock()
	})
}
