package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHowRejectsProjectWithAllProjects(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	cases := []struct {
		name string
		args []string
	}{
		{name: "project then all-projects", args: []string{"--project", "alpha", "--all-projects", "build"}},
		{name: "all-projects then project", args: []string{"--all-projects", "--project", "alpha", "build"}},
		{name: "equals project form", args: []string{"--project=alpha", "--all-projects", "build"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := runHow(t.TempDir(), tc.args, &out)
			if err == nil {
				t.Fatalf("runHow(%v) unexpectedly succeeded; stdout=%q", tc.args, out.String())
			}
			msg := err.Error()
			if !strings.Contains(msg, "--project") || !strings.Contains(msg, "--all-projects") {
				t.Fatalf("runHow(%v) error = %q, want both --project and --all-projects named", tc.args, msg)
			}
			if out.Len() != 0 {
				t.Fatalf("runHow(%v) wrote stdout %q on flag conflict", tc.args, out.String())
			}
		})
	}
}
