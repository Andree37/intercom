package main

import "testing"

func TestUnreadLine(t *testing.T) {
	if unreadLine(0) != "" {
		t.Fatal("none: nothing, so the status entry disappears")
	}
	if got := unreadLine(3); got != "✉ 3 unread" {
		t.Fatalf("got %q", got)
	}
	t.Setenv("IC_HOME", t.TempDir())
	if n := len(unread("human")); n != 0 {
		t.Fatalf("empty inbox: %d", n)
	}
}
