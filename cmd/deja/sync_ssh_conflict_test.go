package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncSSHRejectsPullWithBoth(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	dir := t.TempDir()
	err := runSyncSSH(dir, []string{"host.invalid", "--pull", "--both"})
	if err == nil {
		t.Fatal("runSyncSSH(host.invalid, --pull, --both) unexpectedly succeeded")
	}
	msg := err.Error()
	if !strings.Contains(msg, "--pull") || !strings.Contains(msg, "--both") {
		t.Fatalf("error = %q, want both --pull and --both named", msg)
	}
	if matches, globErr := filepath.Glob(filepath.Join(dir, "*")); globErr != nil || len(matches) != 0 {
		t.Fatalf("expected no index or watermark files created on conflict, got %v (err=%v)", matches, globErr)
	}
}
