package protocol

import (
	"regexp"
	"strings"
)

// link matches a URL, with or without scheme: a bare domain needs a common
// ending, so that "fim.tchau" is not one.
var link = regexp.MustCompile(`(?i)\b(?:https?://[^\s<>"]+|(?:[a-z0-9-]+\.)+(?:com|net|org|gg|br|io|me|tv|dev|app|xyz|info|co|gl|ly|be)\b(?:[/?#][^\s<>"]*)?)`)

// HasLink reports whether s has something Linkify would make clickable.
func HasLink(s string) bool { return link.MatchString(s) }

// Linkify returns t with every URL in it underlined and opening on click. t is
// not modified.
func Linkify(t Text) Text {
	var extra []Text
	for _, e := range t.Extra {
		extra = append(extra, Linkify(e))
	}
	found := link.FindAllStringIndex(t.Text, -1)
	if found == nil {
		t.Extra = extra
		return t
	}
	// The pieces are children of t, so they keep its style.
	var parts []Text
	end := 0
	for _, m := range found {
		url := strings.TrimRight(t.Text[m[0]:m[1]], ".,;:!?)]}'")
		if m[0] > end {
			parts = append(parts, T(t.Text[end:m[0]]))
		}
		target := url
		if !strings.Contains(target, "://") {
			target = "https://" + target
		}
		// "http://" alone or "http:///x" has no host: left as text.
		if _, rest, _ := strings.Cut(target, "://"); rest == "" || strings.ContainsRune("/?#", rune(rest[0])) {
			continue
		}
		target = escapeURI(target)
		parts = append(parts, Text{Text: url, Underlined: true, Click: &Action{Action: "open_url", Value: target}})
		end = m[0] + len(url)
	}
	if end < len(t.Text) {
		parts = append(parts, T(t.Text[end:]))
	}
	t.Text, t.Extra = "", append(parts, extra...)
	return t
}

// escapeURI percent-encodes what Java's URI refuses: the client fails to decode
// a whole packet over one bad open_url.
func escapeURI(u string) string {
	const hex = "0123456789ABCDEF"
	isHex := func(i int) bool { return i < len(u) && strings.IndexByte("0123456789abcdefABCDEF", u[i]) >= 0 }
	var b strings.Builder
	fragment := false
	for i := 0; i < len(u); i++ {
		c := u[i]
		ok := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			strings.IndexByte("-._~:/?@!$&'()*+,;=", c) >= 0 ||
			c == '%' && isHex(i+1) && isHex(i+2) ||
			c == '#' && !fragment
		fragment = fragment || c == '#'
		if ok {
			b.WriteByte(c)
		} else {
			b.Write([]byte{'%', hex[c>>4], hex[c&15]})
		}
	}
	return b.String()
}
