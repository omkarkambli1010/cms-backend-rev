package handlers

import (
	"strings"
	"testing"
)

func TestCheckXML(t *testing.T) {
	const decl = `<?xml version="1.0" encoding="UTF-8"?>`

	good := map[string]string{
		"sitemap":            decl + "\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\"><url><loc>https://a.in/</loc></url></urlset>\n",
		"no declaration":     "<urlset></urlset>",
		"byte order mark":    string(rune(0xFEFF)) + decl + "<rss/>",
		"comment after root": "<rss></rss><!-- built by hand -->",
	}
	for name, content := range good {
		if msg := checkXML(content); msg != "" {
			t.Errorf("%s: rejected: %s", name, msg)
		}
	}

	bad := map[string]string{
		"empty":            "   ",
		"plain text":       "hello",
		"unclosed":         "<urlset><url></urlset>",
		"two roots":        "<a></a><b></b>",
		"text after root":  "<a></a>oops",
		"declaration only": decl,
		"other encoding":   `<?xml version="1.0" encoding="ISO-8859-1"?><a/>`,
		"too large":        "<a>" + strings.Repeat("x", maxSEOFileBytes) + "</a>",
	}
	for name, content := range bad {
		if msg := checkXML(content); msg == "" {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestSEOFileName(t *testing.T) {
	for _, name := range []string{"sitemap.xml", "news-sitemap.xml", "a_1.b.xml"} {
		if !seoFileName.MatchString(name) {
			t.Errorf("%q rejected", name)
		}
	}
	for _, name := range []string{"Sitemap.xml", "sitemap.txt", ".xml", "-a.xml", "../a.xml", "a.xml.exe", strings.Repeat("a", 100) + ".xml"} {
		if seoFileName.MatchString(name) {
			t.Errorf("%q accepted", name)
		}
	}
}
