package main

import (
	"io"
	"os"

	"github.com/mattn/go-isatty"
	"github.com/threatcl/threatcl/internal/ui"
)

type IOStreams struct {
	In       io.Reader
	Out      io.Writer
	ErrOut   io.Writer
	IsTTY    bool
	IsErrTTY bool
}

func DefaultIOStreams() *IOStreams {
	return NewIOStreams(os.Stdin, os.Stdout, os.Stderr)
}

func NewIOStreams(in io.Reader, out, errOut io.Writer) *IOStreams {
	if in == nil {
		in = os.Stdin
	}
	if out == nil {
		out = os.Stdout
	}
	if errOut == nil {
		errOut = os.Stderr
	}

	return &IOStreams{
		In:       in,
		Out:      out,
		ErrOut:   errOut,
		IsTTY:    isTerminal(out),
		IsErrTTY: isTerminal(errOut),
	}
}

func NewIOStreamsWithTTY(in io.Reader, out, errOut io.Writer, isTTY, isErrTTY bool) *IOStreams {
	if in == nil {
		in = os.Stdin
	}
	if out == nil {
		out = os.Stdout
	}
	if errOut == nil {
		errOut = os.Stderr
	}

	return &IOStreams{
		In:       in,
		Out:      out,
		ErrOut:   errOut,
		IsTTY:    isTTY,
		IsErrTTY: isErrTTY,
	}
}

func (s *IOStreams) UI() *ui.Writer {
	if s == nil {
		return DefaultIOStreams().UI()
	}
	return ui.NewWithTTY(s.Out, s.IsTTY)
}

func (s *IOStreams) ErrUI() *ui.Writer {
	if s == nil {
		return DefaultIOStreams().ErrUI()
	}
	return ui.NewWithTTY(s.ErrOut, s.IsErrTTY)
}

func (s *IOStreams) InputHasData() (bool, error) {
	if s == nil || s.In == nil {
		return DefaultIOStreams().InputHasData()
	}
	f, ok := s.In.(*os.File)
	if !ok {
		return true, nil
	}
	info, err := f.Stat()
	if err != nil {
		return false, err
	}
	return info.Mode()&os.ModeCharDevice == 0 && info.Size() > 0, nil
}

func (g *GlobalCmdOptions) Streams() *IOStreams {
	if g == nil {
		return DefaultIOStreams()
	}
	if g.streams == nil {
		g.streams = DefaultIOStreams()
	}
	return g.streams
}

func (g *GlobalCmdOptions) SetStreams(streams *IOStreams) {
	if g != nil {
		g.streams = streams
	}
}

func (g *GlobalCmdOptions) UI() *ui.Writer {
	return g.Streams().UI()
}

func (g *GlobalCmdOptions) ErrUI() *ui.Writer {
	return g.Streams().ErrUI()
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}
