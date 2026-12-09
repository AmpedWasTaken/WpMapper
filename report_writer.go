package main

import "io"

// reportWriter retains the first output error, even if a formatting helper
// ignores an intermediate write result. Never report a truncated export as
// successful.
type reportWriter struct {
	dest io.Writer
	err  error
}

func (w *reportWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	n, err := w.dest.Write(p)
	if err == nil && n != len(p) {
		err = io.ErrShortWrite
	}
	if err != nil {
		w.err = err
	}
	return n, err
}
