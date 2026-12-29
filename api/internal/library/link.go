package library

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

const maxLink = 2000

var hasScheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*://`)

// CleanLink checks a web address and adds https:// when it is left out. Only
// web pages are allowed, because the web app turns the address into a link and
// others, such as javascript:, could run code there.
func CleanLink(link string) (string, error) {
	link = strings.TrimSpace(link)
	if link == "" {
		return "", nil
	}
	if len(link) > maxLink {
		return "", invalid("A link can be at most %d characters.", maxLink)
	}
	if !hasScheme.MatchString(link) {
		link = "https://" + link
	}
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || !strings.Contains(strings.Trim(u.Hostname(), "."), ".") ||
		u.User != nil || strings.ContainsFunc(link, unicode.IsSpace) {
		return "", invalid("The link must be a web address, such as https://example.com/post.")
	}
	return link, nil
}
