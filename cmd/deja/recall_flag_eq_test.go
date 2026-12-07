package main

import (
	"io"
	"strings"
	"testing"
)

func TestRecallUnknownFlagWithEquals(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	cases := []struct {
		name       string
		args       []string
		wantSubstr string
	}{
		{
			name:       "unknown flag with equals preserves =value",
			args:       []string{"--bogus=1", "query"},
			wantSubstr: `unknown flag "--bogus=1"`,
		},
		{
			name:       "known value flag with equals still splits",
			args:       []string{"--limit=notanumber", "query"},
			wantSubstr: `recall: --limit wants a positive number, got "notanumber"`,
		},
		{
			name:       "known project flag works before unknown flag with equals",
			args:       []string{"--project=alpha", "--unknown=val", "query"},
			wantSubstr: `unknown flag "--unknown=val"`,
		},
		{
			name:       "dash-prefixed token after double dash becomes query term",
			args:       []string{"--harness=not-a-real-harness", "--", "--bogus=1"},
			wantSubstr: `is not a harness deja knows`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := runRecall(t.TempDir(), tc.args, io.Discard)
			if err == nil {
				t.Fatalf("expected error for args %v, got nil", tc.args)
			}
			if !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("error %q missing %q", err.Error(), tc.wantSubstr)
			}
		})
	}
}
