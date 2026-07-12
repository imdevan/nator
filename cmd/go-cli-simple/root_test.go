package main

import (
	"bytes"
	"testing"
)

func TestRootCmd(t *testing.T) {
	cmd := newRootCmd()
	b := &bytes.Buffer{}
	cmd.SetOut(b)
	cmd.SetErr(b)

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := b.String()
	want := "Hello there!\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

