package main

import (
	"strings"
	"testing"
)

const wantUsage = "Usage: nevis [options] [files...]\n\nOptions:\n  -version\n        Print version information\n"

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantStdout string
		wantStderr string
		wantError  bool
	}{
		{
			name:       "no arguments",
			wantStdout: "Nevis: no files specified\n",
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
			name:       "single file",
			args:       []string{"main.go"},
			wantStdout: "main.go\n",
		},
		{
			name:       "multiple files",
			args:       []string{"main.go", "config.go", "README.md"},
			wantStdout: "main.go\nconfig.go\nREADME.md\n",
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

			err := run(tt.args, &stdout, &stderr)

			if tt.wantError && err == nil {
				t.Fatal("expected an error, got nil")
			}

			if !tt.wantError && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got := stdout.String(); got != tt.wantStdout {
				t.Errorf("stdout mismatch:\n got: %q\nwant: %q", got, tt.wantStdout)
			}

			if got := stderr.String(); got != tt.wantStderr {
				t.Errorf("stderr mismatch:\n got: %q\nwant: %q", got, tt.wantStderr)
			}
		})
	}
}
