package cli

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

const spinnerFrames = "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"

const spinnerInterval = 100 * time.Millisecond

// Spinner mirrors zx's spinner: frames on stderr every 100ms, then the line is
// blanked with Width-1 spaces and a carriage return.
type Spinner struct {
	io   *IO
	stop chan struct{}
	done chan struct{}
	once sync.Once
}

// StartSpinner starts a spinner on stderr. It is a no-op when CI is set or
// under --json (CONTRACT #20). Stop is safe to call more than once.
func (s *IO) StartSpinner(text string, jsonOut bool) *Spinner {
	sp := &Spinner{io: s}
	if !s.Spin || jsonOut {
		return sp
	}

	sp.stop = make(chan struct{})
	sp.done = make(chan struct{})

	s.mu.Lock()
	s.spinner = sp
	s.mu.Unlock()

	go sp.run(text)
	return sp
}

func (sp *Spinner) run(text string) {
	defer close(sp.done)

	frames := []rune(spinnerFrames)
	ticker := time.NewTicker(spinnerInterval)
	defer ticker.Stop()

	for i := 0; ; i++ {
		select {
		case <-sp.stop:
			return
		case <-ticker.C:
			_, _ = fmt.Fprintf(sp.io.Err, "  %c %s\r", frames[i%len(frames)], text)
		}
	}
}

// Stop halts the spinner and clears its line.
func (sp *Spinner) Stop() {
	if sp.stop == nil {
		return
	}
	sp.once.Do(func() {
		close(sp.stop)
		<-sp.done
		_, _ = fmt.Fprint(sp.io.Err, strings.Repeat(" ", max(sp.io.Width-1, 0))+"\r")

		sp.io.mu.Lock()
		if sp.io.spinner == sp {
			sp.io.spinner = nil
		}
		sp.io.mu.Unlock()
	})
}

// stopSpinner stops whichever spinner is running, e.g. on SIGINT.
func (s *IO) stopSpinner() {
	s.mu.Lock()
	sp := s.spinner
	s.mu.Unlock()
	if sp != nil {
		sp.Stop()
	}
}
