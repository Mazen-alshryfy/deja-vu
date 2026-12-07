package main

import (
	"io"
	"strings"
	"testing"
)

func TestRepoCandidatesPositionalVsUnknownFlag(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	cases := []struct {
		name       string
		args       []string
		wantSubstr string
		wantAbsent string
	}{
		{
			name:       "positional argument",
			args:       []string{"extra"},
			wantSubstr: `repo candidates takes no positional arguments — got "extra"`,
			wantAbsent: "unknown flag",
		},
		{
			name:       "double-dash unknown flag",
			args:       []string{"--bogus"},
			wantSubstr: `unknown flag "--bogus"`,
			wantAbsent: "positional",
		},
		{
			name:       "single-dash unknown flag",
			args:       []string{"-x"},
			wantSubstr: `unknown flag "-x"`,
			wantAbsent: "positional",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := runRepoCandidates(t.TempDir(), io.Discard, tc.args)
			if err == nil {
				t.Fatalf("expected error for args %v, got nil", tc.args)
			}
			msg := err.Error()
			if !strings.Contains(msg, tc.wantSubstr) {
				t.Fatalf("error %q missing %q", msg, tc.wantSubstr)
			}
			if tc.wantAbsent != "" && strings.Contains(msg, tc.wantAbsent) {
				t.Fatalf("error %q unexpectedly contains %q", msg, tc.wantAbsent)
			}
		})
	}
}
