package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDoctorPositionalVsUnknownFlag(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	cases := []struct {
		name        string
		args        []string
		wantContain string
		forbid      string
	}{
		{name: "positional word", args: []string{"extra"}, wantContain: "positional", forbid: "unknown flag"},
		{name: "empty positional", args: []string{""}, wantContain: "positional", forbid: "unknown flag"},
		{name: "unknown long flag", args: []string{"--bogus"}, wantContain: `doctor: unknown flag "--bogus"`, forbid: "positional"},
		{name: "unknown short flag", args: []string{"-x"}, wantContain: `doctor: unknown flag "-x"`, forbid: "positional"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := runDoctor(&out, tc.args, nil, t.TempDir())
			if err == nil {
				t.Fatalf("runDoctor(%v) unexpectedly succeeded", tc.args)
			}
			msg := err.Error()
			if !strings.Contains(msg, tc.wantContain) {
				t.Fatalf("runDoctor(%v) error = %q, want substring %q", tc.args, msg, tc.wantContain)
			}
			if strings.Contains(msg, tc.forbid) {
				t.Fatalf("runDoctor(%v) error = %q, unexpectedly contains %q", tc.args, msg, tc.forbid)
			}
		})
	}
}
