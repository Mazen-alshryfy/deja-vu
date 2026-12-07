package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestFilesRejectsProjectWithAllProjects(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	cases := []struct {
		name string
		args []string
	}{
		{name: "text mode", args: []string{"--project", "alpha", "--all-projects", "main.go"}},
		{name: "json mode", args: []string{"--json", "--project", "alpha", "--all-projects", "main.go"}},
		{name: "equals project form", args: []string{"--all-projects", "--project=alpha", "main.go"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := runFiles(t.TempDir(), tc.args, &out)
			if err == nil {
				t.Fatalf("runFiles(%v) unexpectedly succeeded; stdout=%q", tc.args, out.String())
			}
			msg := err.Error()
			if !strings.Contains(msg, "--project") || !strings.Contains(msg, "--all-projects") {
				t.Fatalf("runFiles(%v) error = %q, want both --project and --all-projects named", tc.args, msg)
			}
			if out.Len() != 0 {
				t.Fatalf("runFiles(%v) wrote stdout %q on flag conflict", tc.args, out.String())
			}
		})
	}
}
