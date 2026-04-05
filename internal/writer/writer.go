package writer

import "os/exec"

// Opener opens a URL via the system.
type Opener interface {
	Open(url string) error
}

// SystemOpener uses macOS `open` command.
type SystemOpener struct{}

func (s *SystemOpener) Open(url string) error {
	return exec.Command("open", url).Run()
}

// Writer creates/updates Things 3 items via URL scheme.
type Writer struct {
	opener Opener
}

func NewWriter(opener Opener) *Writer {
	return &Writer{opener: opener}
}

func NewDefaultWriter() *Writer {
	return &Writer{opener: &SystemOpener{}}
}

func (w *Writer) Add(opts AddOpts) error {
	return w.opener.Open(BuildAddURL(opts))
}

func (w *Writer) AddProject(opts AddProjectOpts) error {
	return w.opener.Open(BuildAddProjectURL(opts))
}

func (w *Writer) Update(opts UpdateOpts) error {
	return w.opener.Open(BuildUpdateURL(opts))
}

func (w *Writer) UpdateProject(opts UpdateProjectOpts) error {
	return w.opener.Open(BuildUpdateProjectURL(opts))
}

func (w *Writer) Show(target string) error {
	return w.opener.Open(BuildShowURL(target))
}
