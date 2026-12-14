// Package register holds the register of the organization's public repositories.
// Each repository is a sheet, numbered in the order it joined the register; those that
// join together are numbered in the order they were started. A number is given once and
// never reused: a repository that stops being public keeps its number, marked
// withdrawn, and a renamed one keeps it too, since sheets are matched by the
// repository's id.
package register

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Register is every sheet ever given a number, in number order.
type Register struct {
	// Org is the organization the sheets belong to.
	Org    string  `json:"org"`
	Sheets []Sheet `json:"sheets"`
}

// Sheet is one repository. Fetch fills every field but Number and For. It keeps a
// sheet's Number always, and its For while the repository is public; a withdrawn
// sheet's For is cleared, and a repository that returns waits for a new one.
type Sheet struct {
	Number int `json:"number"`
	// ID is the repository's id on GitHub, which a rename doesn't change.
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// For is one line of Markdown, written by hand, on what the repository is for. The
	// profile leaves out a current sheet without one, and the daily run fails, naming it,
	// until it is written.
	For string `json:"for,omitempty"`
	// Description is GitHub's description of the repository, for reference in writing
	// For. The profile doesn't show it.
	Description string `json:"description"`
	// Started is the day the repository was created, YYYY-MM-DD.
	Started string `json:"started"`
	Branch  string `json:"branch"`
	// Release is the latest release's tag, or empty if there is none.
	Release  string `json:"release,omitempty"`
	Archived bool   `json:"archived,omitempty"`
	// Lines counts every line of every .go file in the tarball of the default branch,
	// tests included, leaving out vendor and testdata directories.
	Lines int `json:"lines"`
	// Withdrawn marks a repository that is no longer public. It keeps its number and
	// name; its For and Description are cleared, so the register stops describing it.
	Withdrawn bool `json:"withdrawn,omitempty"`
}

// Load reads the register at path.
func Load(path string) (*Register, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r Register
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := r.valid(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &r, nil
}

// Save writes the register to path, indented, with a newline at the end. It leaves
// characters such as & as they are, so a line written by hand reads the same in the
// file.
func (r *Register) Save(path string) error {
	if err := r.valid(); err != nil {
		return err
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}

// valid reports a register without an organization, or one whose sheets are out of
// order, lack a name or an id, share an id, give two current sheets one name, or hold a
// For of more than one line. A withdrawn sheet's name may be taken again, since GitHub
// lets a new repository have it.
func (r *Register) valid() error {
	if r.Org == "" {
		return errors.New("the register names no organization")
	}
	ids, names := map[int64]bool{}, map[string]bool{}
	for i, s := range r.Sheets {
		switch {
		case s.Number != i+1:
			return fmt.Errorf("sheet %q is number %d, but sits at %d", s.Name, s.Number, i+1)
		case s.Name == "":
			return fmt.Errorf("sheet %02d has no name", s.Number)
		case s.ID <= 0:
			return fmt.Errorf("sheet %02d (%s) has no id", s.Number, s.Name)
		case ids[s.ID]:
			return fmt.Errorf("sheet %02d (%s) repeats a repository id: %d", s.Number, s.Name, s.ID)
		case !s.Withdrawn && names[s.Name]:
			return fmt.Errorf("sheet %02d repeats a current repository: %s", s.Number, s.Name)
		case strings.ContainsAny(s.For, "\r\n"):
			return fmt.Errorf("sheet %02d (%s) has a for line that breaks across lines", s.Number, s.Name)
		}
		ids[s.ID] = true
		if !s.Withdrawn {
			names[s.Name] = true
		}
	}
	return nil
}

// Current returns the sheets that are not withdrawn, in number order.
func (r *Register) Current() []Sheet {
	var out []Sheet
	for _, s := range r.Sheets {
		if !s.Withdrawn {
			out = append(out, s)
		}
	}
	return out
}

// Repo is a repository as GitHub describes it, the input to Merge.
type Repo struct {
	ID          int64
	Name        string
	Description string
	Started     string
	Branch      string
	Release     string
	Archived    bool
	Lines       int
}

// Merge brings the register up to date with repos, the organization's public
// repositories now. A sheet keeps its number and For; its other fields take the
// repository's. A repository without a sheet gets the next number, and those that join
// together are numbered in the order they were started. A sheet whose repository isn't
// in repos is withdrawn, and its For and Description are cleared.
func (r *Register) Merge(repos []Repo) {
	byID := map[int64]Repo{}
	for _, p := range repos {
		byID[p.ID] = p
	}
	for i := range r.Sheets {
		s := &r.Sheets[i]
		p, ok := byID[s.ID]
		if !ok {
			s.Withdrawn, s.For, s.Description = true, "", ""
			continue
		}
		delete(byID, s.ID)
		s.Withdrawn = false
		s.Name, s.Description, s.Started = p.Name, p.Description, p.Started
		s.Branch, s.Release, s.Archived, s.Lines = p.Branch, p.Release, p.Archived, p.Lines
	}

	var fresh []Repo
	for _, p := range byID {
		fresh = append(fresh, p)
	}
	sort.Slice(fresh, func(i, j int) bool {
		if fresh[i].Started != fresh[j].Started {
			return fresh[i].Started < fresh[j].Started
		}
		return fresh[i].ID < fresh[j].ID
	})
	for _, p := range fresh {
		r.Sheets = append(r.Sheets, Sheet{
			Number: len(r.Sheets) + 1, ID: p.ID, Name: p.Name, Description: p.Description,
			Started: p.Started, Branch: p.Branch, Release: p.Release,
			Archived: p.Archived, Lines: p.Lines,
		})
	}
}
