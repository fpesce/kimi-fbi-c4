package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestRun_Flags verifies that the run() argument parsing surface correctly
// handles early exits (--help, --version), configuration errors (unknown
// flags, invalid or missing depth values), and successful continuation.
func TestRun_Flags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout []string
		wantStderr []string
	}{
		{
			name:     "help prints usage and exits 0",
			args:     []string{"--help"},
			wantCode: 0,
			wantStdout: []string{
				"Usage:",
				"--ai",
				"--depth",
				"--color",
			},
		},
		{
			name:       "version prints version and exits 0",
			args:       []string{"--version"},
			wantCode:   0,
			wantStdout: []string{"connect4 1.0.0"},
		},
		{
			name:     "unknown flag exits 2 with help suggestion",
			args:     []string{"--unknown-flag"},
			wantCode: exitErrConfig,
			wantStderr: []string{
				"connect4: unknown flag --unknown-flag",
			},
		},
		{
			name:     "missing depth value exits 2 with parse error",
			args:     []string{"--depth"},
			wantCode: exitErrConfig,
			wantStderr: []string{
				"flag needs an argument",
			},
		},
		{
			name:     "depth out of range exits 2 with range error",
			args:     []string{"--ai", "--depth", "11"},
			wantCode: exitErrConfig,
			wantStderr: []string{
				"depth must be between 1 and 10",
			},
		},
		{
			name:     "depth without ai parses successfully and continues",
			args:     []string{"--depth", "3"},
			wantCode: continueCode,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			stdin := &bytes.Buffer{}
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}

			got := run(stdin, stdout, stderr, tt.args)

			if got != tt.wantCode {
				t.Errorf("exit code: got %d, want %d", got, tt.wantCode)
			}
			out := stdout.String()
			for _, want := range tt.wantStdout {
				if !strings.Contains(out, want) {
					t.Errorf("stdout missing %q: got %q", want, out)
				}
			}
			errOut := stderr.String()
			for _, want := range tt.wantStderr {
				if !strings.Contains(errOut, want) {
					t.Errorf("stderr missing %q: got %q", want, errOut)
				}
			}
		})
	}
}
