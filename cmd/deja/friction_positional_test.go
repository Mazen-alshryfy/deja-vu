package main

import (
	"io"
	"strings"
	"testing"
)

func TestFrictionPositionalVsUnknownFlag(t *testing.T) {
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
			name:       "bare wall id positional argument",
			args:       []string{"abc123"},
			wantSubstr: `friction: unexpected argument "abc123" — pass --settle <id> or --unsettle <id>`,
			wantAbsent: "unknown flag",
		},
		{
			name:       "double-dash unknown flag",
			args:       []string{"--bogus"},
			wantSubstr: `unknown flag "--bogus"`,
			wantAbsent: "unexpected argument",
		},
		{
			name:       "single-dash unknown flag",
			args:       []string{"-x"},
			wantSubstr: `unknown flag "-x"`,
			wantAbsent: "unexpected argument",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := runFriction(t.TempDir(), tc.args, io.Discard)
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
