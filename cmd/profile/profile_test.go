package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mab-go/profile/internal/register"
)

var testRegister = &register.Register{Org: "mab-go", Sheets: []register.Sheet{
	{Number: 1, ID: 1, Name: "nmea", For: "Parses sentences.", Description: "Not shown.", Lines: 4195},
	{Number: 2, ID: 2, Name: "opt", For: "Optional types", Archived: true, Lines: 12},
	{Number: 3, ID: 3, Name: "gone", Withdrawn: true},
	{Number: 4, ID: 4, Name: "golem", For: "Plays | survives *well*.", Release: "v0.2.0", Lines: 26952},
}}

func TestWriteReadmeReplacesOnlyBetweenTheMarkers(t *testing.T) {
	rb, re := markers("register")
	in := "Above.\n" + rb + "\nold table\n" + re + "\nBelow.\n"
	out, err := writeReadme([]byte(in), testRegister)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		"Above.\n" + rb + "\n| Sheet |",
		"| 01 | [nmea](https://github.com/mab-go/nmea) | Parses sentences. | none yet | 4,195 |\n",
		"| 02 | [opt](https://github.com/mab-go/opt) | Optional types | archived | 12 |\n",
		"| 04 | [golem](https://github.com/mab-go/golem) | Plays \\| survives *well*. | " +
			"[v0.2.0](https://github.com/mab-go/golem/releases/tag/v0.2.0) | 26,952 |\n" + re + "\nBelow.\n",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("README lacks %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "old table") || strings.Contains(s, "gone") || strings.Contains(s, "Not shown") {
		t.Errorf("README keeps what it should have replaced:\n%s", s)
	}

	// Writing it again changes nothing.
	again, err := writeReadme(out, testRegister)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, out) {
		t.Error("a second write changed the README")
	}
}

func TestWriteReadmeRefusesMissingOrMisplacedMarkers(t *testing.T) {
	rb, re := markers("register")
	for name, in := range map[string]string{
		"no markers":     "Just prose.\n",
		"end first":      re + "\n" + rb + "\n",
		"repeated begin": rb + "\n" + rb + "\n" + re + "\n",
		"repeated end":   rb + "\n" + re + "\n" + re + "\n",
		"begin mid-line": "Text " + rb + "\n" + re + "\n",
		"end mid-line":   rb + "\n" + re + " text\n",
		"end at the end": rb + "\n" + re,
	} {
		if _, err := writeReadme([]byte(in), testRegister); err == nil {
			t.Errorf("%s: writeReadme accepted it", name)
		}
	}
}

func TestASheetWithNoForWaitsAndIsNamed(t *testing.T) {
	rb, re := markers("register")
	reg := &register.Register{Org: "mab-go", Sheets: []register.Sheet{
		{Number: 1, ID: 1, Name: "old", Withdrawn: true},
		{Number: 2, ID: 2, Name: "kept", For: "Written.", Lines: 5},
		{Number: 3, ID: 3, Name: "fresh", Description: "GitHub's words."},
	}}
	out, err := writeReadme([]byte(rb+"\n"+re+"\n"), reg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "| 02 | [kept]") || strings.Contains(string(out), "fresh") {
		t.Errorf("the register should hold kept and not fresh:\n%s", out)
	}
	err = waitingFor(reg)
	if err == nil || !strings.Contains(err.Error(), "sheet 03 (fresh) waits") || strings.Contains(err.Error(), "old") {
		t.Errorf("waitingFor = %v, want sheet 03 named, and not the withdrawn one", err)
	}
	reg.Sheets[2].For = "Now written."
	if err := waitingFor(reg); err != nil {
		t.Errorf("waitingFor with every line written = %v", err)
	}
}

func TestRegisterSectionLinksToTheRegistersOrgAndEscapesTags(t *testing.T) {
	got := registerSection("other-org", []register.Sheet{
		{Number: 1, ID: 1, Name: "r", For: "A tool, `a\\b`, a | b.", Release: "v1.0.0|odd)"},
	})
	want := "| 01 | [r](https://github.com/other-org/r) | A tool, `a\\b`, a \\| b. | " +
		"[v1.0.0\\|odd)](https://github.com/other-org/r/releases/tag/v1.0.0%7Codd%29) | 0 |\n"
	if !strings.HasSuffix(got, want) {
		t.Errorf("row =\n%s\nwant suffix\n%s", got, want)
	}
}

func TestAnArchivedSheetKeepsItsLastRelease(t *testing.T) {
	got := registerSection("mab-go", []register.Sheet{
		{Number: 1, ID: 1, Name: "done", For: "Finished.", Release: "v1.0.0", Archived: true, Lines: 8802},
		{Number: 2, ID: 2, Name: "left", For: "Left off.", Archived: true, Lines: 12},
	})
	for _, want := range []string{
		"| 01 | [done](https://github.com/mab-go/done) | Finished. | " +
			"archived at [v1.0.0](https://github.com/mab-go/done/releases/tag/v1.0.0) | 8,802 |\n",
		"| 02 | [left](https://github.com/mab-go/left) | Left off. | archived | 12 |\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("register lacks %q:\n%s", want, got)
		}
	}
}

func TestRunWritesThenChecksThroughALink(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "profile"), 0o755); err != nil {
		t.Fatal(err)
	}
	rb, re := markers("register")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(rb+"\n"+re+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../README.md", filepath.Join(dir, "profile", "README.md")); err != nil {
		t.Fatal(err)
	}
	if err := testRegister.Save(filepath.Join(dir, "profile", "register.json")); err != nil {
		t.Fatal(err)
	}
	profile := filepath.Join(dir, "profile")
	if err := run([]string{"-dir", profile, "-check"}); err == nil {
		t.Error("-check passed before the register was written")
	}
	if err := run([]string{"-dir", profile}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-dir", profile, "-check"}); err != nil {
		t.Errorf("-check after writing: %v", err)
	}
	if fi, err := os.Lstat(filepath.Join(profile, "README.md")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("profile/README.md is no longer a link: %v", err)
	}
}

func TestThousands(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 26952: "26,952", 1234567: "1,234,567"} {
		if got := thousands(n); got != want {
			t.Errorf("thousands(%d) = %q, want %q", n, got, want)
		}
	}
}
