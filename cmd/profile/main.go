// Command profile writes the register into the organization's profile: a table of
// every current sheet whose line on what it is for has been written, written into the
// README between its markers. Everything else in the README is written by hand and kept
// as it is.
//
// It reads the register from register.json in -dir, and writes README.md there. With
// -check it writes nothing, and fails if README.md differs from what it would write.
// With -waiting it writes nothing, and fails if a current sheet still waits for its
// line, naming it.
//
//	go run ./cmd/profile -dir profile
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mab-go/profile/internal/register"
)

func main() {
	err := run(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "profile:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("profile", flag.ContinueOnError)
	dir := fs.String("dir", "profile", "the directory that holds register.json and README.md")
	check := fs.Bool("check", false, "write nothing; fail if README.md is stale")
	waiting := fs.Bool("waiting", false, "write nothing; fail if a current sheet has no for line")
	if err := fs.Parse(args); err != nil {
		return err
	}

	reg, err := register.Load(filepath.Join(*dir, "register.json"))
	if err != nil {
		return err
	}
	if *waiting {
		return waitingFor(reg)
	}
	// README.md may be a link to another file, as the profile's is to the repository's
	// own README; reading and writing it follow the link.
	path := filepath.Join(*dir, "README.md")
	old, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	readme, err := writeReadme(old, reg)
	if err != nil {
		return err
	}
	if *check {
		if !bytes.Equal(old, readme) {
			return errors.New("README.md's register is stale, so run make profile")
		}
		return nil
	}
	return os.WriteFile(path, readme, 0o644)
}

// waitingFor fails if a current sheet has no line on what it is for, naming each such
// sheet and what to do.
func waitingFor(reg *register.Register) error {
	var names []string
	for _, s := range reg.Current() {
		if s.For == "" {
			names = append(names, fmt.Sprintf("%02d (%s)", s.Number, s.Name))
		}
	}
	if len(names) == 0 {
		return nil
	}
	return fmt.Errorf("sheet %s waits for its for line: write it in register.json, run make profile, and push",
		strings.Join(names, ", sheet "))
}
