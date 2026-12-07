package main

import (
	"strings"
	"testing"
)

func TestReviewSplitKnownValueFlags(t *testing.T) {
	t.Run("rejects =value on boolean and unknown flags", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			args []string
			want string
		}{
			{
				name: "boolean flag with =false",
				args: []string{"--json=false", "HEAD"},
				want: `unknown flag "--json=false"`,
			},
			{
				name: "unknown flag with =value",
				args: []string{"--bogus=1", "HEAD"},
				want: `unknown flag "--bogus=1"`,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				_, err := parseReview(tc.args)
				if err == nil {
					t.Fatalf("expected error for args %v, got nil", tc.args)
				}
				if !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("error %q missing %q", err.Error(), tc.want)
				}
			})
		}
	})

	t.Run("splits known value flags and respects double dash", func(t *testing.T) {
		opts, err := parseReview([]string{"--project=alpha", "--harness=claude", "--limit=5", "HEAD"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if opts.Project != "alpha" || opts.Harness != "claude" || opts.Limit != 5 || opts.Rev != "HEAD" {
			t.Fatalf("unexpected parsed options: %+v", opts)
		}

		opts, err = parseReview([]string{"--", "--bogus=1"})
		if err != nil {
			t.Fatalf("unexpected error after --: %v", err)
		}
		if opts.Rev != "--bogus=1" {
			t.Fatalf("got Rev=%q, want %q", opts.Rev, "--bogus=1")
		}
	})
}
