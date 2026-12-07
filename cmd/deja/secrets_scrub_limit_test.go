package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestSecretsRejectsLimitWithScrub(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	cases := []struct {
		name string
		args []string
	}{
		{name: "scrub and limit", args: []string{"--scrub", "--limit", "1"}},
		{name: "scrub dry-run and limit", args: []string{"--scrub", "--dry-run", "--limit", "1"}},
		{name: "limit equals before scrub", args: []string{"--limit=1", "--scrub"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := runSecrets(t.TempDir(), tc.args, &out)
			if err == nil {
				t.Fatalf("runSecrets(%v) unexpectedly succeeded; stdout=%q", tc.args, out.String())
			}
			msg := err.Error()
			if !strings.Contains(msg, "--limit") || !strings.Contains(msg, "--scrub") {
				t.Fatalf("runSecrets(%v) error = %q, want both --limit and --scrub named", tc.args, msg)
			}
			if out.Len() != 0 {
				t.Fatalf("runSecrets(%v) wrote stdout %q on flag conflict", tc.args, out.String())
			}
		})
	}
}
