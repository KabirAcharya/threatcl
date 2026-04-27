package ui

import (
	"fmt"
	"os"
	"sync"
	"time"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Spinner starts an animated spinner with a message.
// Returns a stop function that blocks until the spinner line is fully cleared.
// In non-TTY mode, prints the message once without animation.
func (w *Writer) Spinner(msg string) func() {
	if !w.isTTY {
		fmt.Fprintf(w.out, "› %s...\n", msg)
		return func() {}
	}

	done := make(chan struct{})
	cleared := make(chan struct{})
	var once sync.Once

	go func() {
		i := 0
		for {
			select {
			case <-done:
				fmt.Fprintf(w.out, "\r\033[K")
				close(cleared)
				return
			default:
				frame := spinnerFrames[i%len(spinnerFrames)]
				fmt.Fprintf(w.out, "\r%s %s", w.Primary(frame), msg)
				i++
				time.Sleep(80 * time.Millisecond)
			}
		}
	}()

	return func() {
		once.Do(func() {
			close(done)
			<-cleared // block until the line is actually cleared
		})
	}
}

// SpinnerWriter is not used directly — the pipe-based approach in threatcl.go
// handles intercepting stdout. Kept for potential future use.
type SpinnerWriter struct {
	inner   *os.File
	stop    func()
	started bool
	mu      sync.Mutex
	isTTY   bool
}

func NewSpinnerWriter(f *os.File, w *Writer, msg string) *SpinnerWriter {
	sw := &SpinnerWriter{
		inner: f,
		isTTY: w.isTTY,
	}
	sw.stop = w.Spinner(msg)
	return sw
}

func (sw *SpinnerWriter) Write(p []byte) (n int, err error) {
	sw.mu.Lock()
	if !sw.started {
		sw.started = true
		sw.stop()
		sw.mu.Unlock()
		return sw.inner.Write(p)
	}
	sw.mu.Unlock()
	return sw.inner.Write(p)
}

func (sw *SpinnerWriter) Stop() {
	sw.mu.Lock()
	defer sw.mu.Unlock()
	if !sw.started {
		sw.started = true
		sw.stop()
	}
}

func (sw *SpinnerWriter) File() *os.File {
	return sw.inner
}
