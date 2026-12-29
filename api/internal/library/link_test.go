package library

import (
	"strings"
	"testing"
)

func TestCleanLink(t *testing.T) {
	for in, want := range map[string]string{
		"":     "",
		"  \t": "",
		" https://substack.com/inbox/post/229213775 ": "https://substack.com/inbox/post/229213775",
		"example.com/a?b=c#d":                         "https://example.com/a?b=c#d",
		"http://example.com":                          "http://example.com",
		"example.com/?next=https://other.example/":    "https://example.com/?next=https://other.example/",
	} {
		if got, err := CleanLink(in); err != nil || got != want {
			t.Errorf("CleanLink(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{
		"javascript:alert(1)", "javascript://example.com/%0aalert(1)", "data:text/html,hi", "ftp://example.com/a",
		"Sam", "https://", "https://exa mple.com", "https://bank.example@other.example/", "example.com/" + strings.Repeat("x", maxLink),
	} {
		if got, err := CleanLink(in); err == nil {
			t.Errorf("CleanLink(%q) = %q, want an error", in, got)
		}
	}
}
