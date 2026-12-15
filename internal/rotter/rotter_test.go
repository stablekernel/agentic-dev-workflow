package rotter

import (
	"bytes"
	"testing"
)

func Test_run_PrintsRotter(t *testing.T) {
	var buf bytes.Buffer

	run(&buf)

	if got, want := buf.String(), "rotter\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
