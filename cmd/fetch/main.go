// Command fetch brings the register up to date with the organization's public
// repositories on GitHub: their descriptions, their latest releases, and their lines of
// Go, which it counts from each default branch's tarball. It keeps every sheet's number,
// and the line written by hand on what each is for while it stays public, and gives a
// new repository the next number.
//
// It reads GITHUB_TOKEN from the environment, if it is set, for a higher rate limit.
//
//	go run ./cmd/fetch -file profile/register.json
package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"mab-go/profile/internal/register"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fetch:", err)
		os.Exit(1)
	}
}

func run() error {
	file := flag.String("file", "profile/register.json", "the register to bring up to date")
	flag.Parse()

	reg, err := register.Load(*file)
	if errors.Is(err, os.ErrNotExist) {
		reg, err = &register.Register{Org: "mab-go"}, nil
	}
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	gh := client{api: "https://api.github.com", token: os.Getenv("GITHUB_TOKEN"), http: http.DefaultClient}
	repos, err := gh.repos(ctx, reg.Org)
	if err != nil {
		return err
	}
	reg.Merge(repos)
	return reg.Save(*file)
}

// client asks GitHub's REST API, at api, for what the register needs.
type client struct {
	api   string
	token string
	http  *http.Client
}

// repo is the part of GitHub's description of a repository that the register uses.
type repo struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Fork        bool      `json:"fork"`
	Archived    bool      `json:"archived"`
	Branch      string    `json:"default_branch"`
	Created     time.Time `json:"created_at"`
}

// repos returns the organization's public repositories, leaving out forks and the
// ones whose names start with a dot, such as .github.
func (c client) repos(ctx context.Context, org string) ([]register.Repo, error) {
	var all []repo
	for page := 1; ; page++ {
		var batch []repo
		addr := fmt.Sprintf("%s/orgs/%s/repos?type=public&per_page=100&page=%d", c.api, org, page)
		if err := c.json(ctx, addr, &batch); err != nil {
			return nil, err
		}
		all = append(all, batch...)
		if len(batch) < 100 {
			break
		}
	}

	var out []register.Repo
	for _, r := range all {
		if r.Fork || strings.HasPrefix(r.Name, ".") {
			continue
		}
		release, err := c.release(ctx, org, r.Name)
		if err != nil {
			return nil, err
		}
		lines, err := c.lines(ctx, org, r.Name, r.Branch)
		if err != nil {
			return nil, err
		}
		out = append(out, register.Repo{
			ID: r.ID, Name: r.Name, Description: r.Description,
			Started: r.Created.UTC().Format(time.DateOnly),
			Branch:  r.Branch, Release: release, Archived: r.Archived, Lines: lines,
		})
	}
	return out, nil
}

// release returns the tag of the repository's latest release, or empty if it has
// none.
func (c client) release(ctx context.Context, org, name string) (string, error) {
	var rel struct {
		Tag string `json:"tag_name"`
	}
	err := c.json(ctx, fmt.Sprintf("%s/repos/%s/%s/releases/latest", c.api, org, name), &rel)
	if errors.Is(err, errNotFound) {
		return "", nil
	}
	return rel.Tag, err
}

// lines counts the lines of every .go file in the tarball of the repository's branch,
// leaving out vendor and testdata directories. A repository with nothing pushed yet has
// no tarball, and no lines.
func (c client) lines(ctx context.Context, org, name, branch string) (int, error) {
	body, err := c.get(ctx, fmt.Sprintf("%s/repos/%s/%s/tarball/%s", c.api, org, name, url.PathEscape(branch)))
	if errors.Is(err, errNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	defer func() { _ = body.Close() }() // a read-only body has nothing to flush
	zr, err := gzip.NewReader(body)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	tr := tar.NewReader(zr)
	total := 0
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return total, nil
		}
		if err != nil {
			return 0, fmt.Errorf("%s: %w", name, err)
		}
		if h.Typeflag != tar.TypeReg || !counted(h.Name) {
			continue
		}
		n, err := countLines(tr)
		if err != nil {
			return 0, fmt.Errorf("%s: %s: %w", name, h.Name, err)
		}
		total += n
	}
}

// counted reports whether the file at path, inside a tarball, is Go that the register
// counts.
func counted(path string) bool {
	if !strings.HasSuffix(path, ".go") {
		return false
	}
	for dir := range strings.SplitSeq(path, "/") {
		if dir == "vendor" || dir == "testdata" {
			return false
		}
	}
	return true
}

// countLines counts the lines r holds; a last line without a newline counts too.
func countLines(r io.Reader) (int, error) {
	br := bufio.NewReader(r)
	n, last := 0, byte('\n')
	buf := make([]byte, 32*1024)
	for {
		k, err := br.Read(buf)
		n += bytes.Count(buf[:k], []byte{'\n'})
		if k > 0 {
			last = buf[k-1]
		}
		if err == io.EOF {
			if last != '\n' {
				n++
			}
			return n, nil
		}
		if err != nil {
			return 0, err
		}
	}
}

var errNotFound = errors.New("not found")

// json gets addr and decodes its body into v.
func (c client) json(ctx context.Context, addr string, v any) error {
	body, err := c.get(ctx, addr)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }() // a read-only body has nothing to flush
	return json.NewDecoder(body).Decode(v)
}

// get returns the body of addr, or errNotFound for a 404.
func (c client) get(ctx context.Context, addr string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	switch {
	case resp.StatusCode == http.StatusNotFound:
		_ = resp.Body.Close()
		return nil, fmt.Errorf("%s: %w", addr, errNotFound)
	case resp.StatusCode != http.StatusOK:
		_ = resp.Body.Close()
		return nil, fmt.Errorf("%s: %s", addr, resp.Status)
	}
	return resp.Body, nil
}
