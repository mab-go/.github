package main

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"

	"mab-go/profile/internal/register"
)

// A section of the README that this program writes sits between a begin and an end
// marker, each on a line of its own.
func markers(name string) (begin, end string) {
	return "<!-- begin " + name + ": written by cmd/profile from register.json -->",
		"<!-- end " + name + " -->"
}

// writeReadme returns readme with its register section written from reg.
func writeReadme(readme []byte, reg *register.Register) ([]byte, error) {
	return replace(readme, "register", registerSection(reg.Org, reg.Current()))
}

// replace returns readme with what lies between the named section's markers replaced
// by body. It fails unless each marker appears exactly once, on a line of its own,
// begin before end.
func replace(readme []byte, name, body string) ([]byte, error) {
	begin, end := markers(name)
	i, err := line(readme, begin)
	if err != nil {
		return nil, err
	}
	j, err := line(readme, end)
	if err != nil {
		return nil, err
	}
	if j < i {
		return nil, fmt.Errorf("README.md has %q before %q", end, begin)
	}
	var b bytes.Buffer
	b.Write(readme[:i+len(begin)])
	b.WriteString("\n")
	b.WriteString(body)
	b.Write(readme[j:])
	return b.Bytes(), nil
}

// line returns where marker starts in readme, failing unless it appears exactly once
// and on a line of its own.
func line(readme []byte, marker string) (int, error) {
	if n := bytes.Count(readme, []byte(marker)); n != 1 {
		return 0, fmt.Errorf("README.md has %q %d times, not once", marker, n)
	}
	i := bytes.Index(readme, []byte(marker))
	after := readme[i+len(marker):]
	if (i > 0 && readme[i-1] != '\n') || !bytes.HasPrefix(after, []byte("\n")) {
		return 0, fmt.Errorf("README.md has %q, but not on a line of its own", marker)
	}
	return i, nil
}

// registerSection is the register as a table, a row for each current sheet whose line
// on what it is for has been written. A sheet without one waits, since nothing written
// by hand describes it yet; profile -waiting names it.
func registerSection(org string, sheets []register.Sheet) string {
	var b strings.Builder
	b.WriteString("| Sheet | Repository | For | Release | Lines of Go |\n")
	b.WriteString("| ---: | --- | --- | --- | ---: |\n")
	for _, s := range sheets {
		if s.For == "" {
			continue
		}
		repo := "https://github.com/" + org + "/" + s.Name
		// An archived repository can make no new release, so its latest is its last.
		release := "none yet"
		if s.Release != "" {
			release = fmt.Sprintf("[%s](%s/releases/tag/%s)", tag.Replace(s.Release), repo, url.PathEscape(s.Release))
		}
		switch {
		case s.Archived && s.Release != "":
			release = "archived at " + release
		case s.Archived:
			release = "archived"
		}
		fmt.Fprintf(&b, "| %02d | [%s](%s) | %s | %s | %s |\n",
			s.Number, s.Name, repo, cell(s.For), release, thousands(s.Lines))
	}
	return b.String()
}

// cell escapes what would end a table cell. For is Markdown written by hand, so the
// rest of it is left as written; GitHub reads an escaped bar as a bar even in code.
func cell(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}

// tag escapes a release's tag, which git lets hold brackets and bars, as a link's text
// in a table cell.
var tag = strings.NewReplacer(`\`, `\\`, "|", `\|`, "[", `\[`, "]", `\]`)

// thousands writes n with a comma between each group of three digits.
func thousands(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
