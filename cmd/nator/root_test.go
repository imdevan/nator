package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRootCmdNoArgs(t *testing.T) {
	cmd := newRootCmd()
	b := &bytes.Buffer{}
	cmd.SetOut(b)
	cmd.SetErr(b)

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error with no arguments, got nil")
	}

	if !strings.Contains(err.Error(), "accepts 1 arg") {
		t.Errorf("expected argument count error, got: %v", err)
	}
}

