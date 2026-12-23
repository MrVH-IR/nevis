package main

import (
	"errors"
	"strings"
	"testing"
)

const wantUsage = "Usage: nevis [options] [files...]\n\nOptions:\n  -version\n        Print version information\n"

func TestRunWith(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantStdout string
		wantStderr string
		wantError  bool
		wantStart  bool
	}{
		{
			name:      "no arguments",
			wantStart: true,
		},
		{
			name:       "version",
			args:       []string{"--version"},
			wantStdout: "nevis version 0.1.0\n",
		},
		{
			name:       "help",
			args:       []string{"--help"},
			wantStderr: wantUsage,
		},
		{
			name:      "single file",
			args:      []string{"main.go"},
			wantStart: true,
		},
		{
			name:      "multiple files",
			args:      []string{"main.go", "config.go", "README.md"},
			wantStart: true,
		},
		{
			name:       "unknown flag",
			args:       []string{"--unknown"},
			wantStderr: wantUsage,
			wantError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout strings.Builder
			var stderr strings.Builder

			startCount := 0

			err := runWith(
				tt.args,
				&stdout,
				&stderr,
				func() error {
					startCount++
					return nil
				},
			)

			if tt.wantError && err == nil {
				t.Fatal("expected an error, got nil")
			}

			if !tt.wantError && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got := stdout.String(); got != tt.wantStdout {
				t.Errorf(
					"stdout mismatch:\n got: %q\nwant: %q",
					got,
					tt.wantStdout,
				)
			}

			if got := stderr.String(); got != tt.wantStderr {
				t.Errorf(
					"stderr mismatch:\n got: %q\nwant: %q",
					got,
					tt.wantStderr,
				)
			}

			wantStartCount := 0
			if tt.wantStart {
				wantStartCount = 1
			}

			if startCount != wantStartCount {
				t.Errorf(
					"startApp called %d times, want %d",
					startCount,
					wantStartCount,
				)
			}
		})
	}
}

func TestRunWithPropagatesStartupError(t *testing.T) {
	expectedErr := errors.New("startup failed")

	err := runWith(
		nil,
		&strings.Builder{},
		&strings.Builder{},
		func() error {
			return expectedErr
		},
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("got error %v, want %v", err, expectedErr)
	}
}
