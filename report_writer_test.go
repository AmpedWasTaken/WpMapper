package main

import (
	"errors"
	"io"
	"testing"
)

type failedReportOutput struct{ err error }

func (w failedReportOutput) Write(p []byte) (int, error) {
	return 0, w.err
}

func TestReportOutputFailure(t *testing.T) {
	failure := errors.New("output unavailable")
	r := Report{Target: "https://example.test", Mode: "public"}
	for _, format := range []string{"table", "json"} {
		if err := printReport(failedReportOutput{failure}, r, format); !errors.Is(err, failure) {
			t.Errorf("%s report returned %v; want output error", format, err)
		}
	}
}

func TestReportWriterShortWrite(t *testing.T) {
	w := &reportWriter{dest: failedReportOutput{}}
	if _, err := w.Write([]byte("report")); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("expected short write, got %v", err)
	}
	if _, err := w.Write([]byte("again")); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("expected retained error, got %v", err)
	}
}
