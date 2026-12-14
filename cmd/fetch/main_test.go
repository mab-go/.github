package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"mab-go/profile/internal/register"
)

// tarball returns a gzipped tarball holding files, as GitHub's tarball endpoint does:
// a global header first, then each file under a top directory.
func tarball(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	zw := gzip.NewWriter(&b)
	tw := tar.NewWriter(zw)
	if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeXGlobalHeader, Name: "pax_global_header",
		PAXRecords: map[string]string{"comment": "abc123"}}); err != nil {
		t.Fatal(err)
	}
	if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeDir, Name: "o-r-abc123/", Mode: 0o755}); err != nil {
		t.Fatal(err)
	}
	if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeSymlink, Name: "o-r-abc123/link.go", Linkname: "a.go"}); err != nil {
		t.Fatal(err)
	}
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: "o-r-abc123/" + name, Mode: 0o644, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// fakeGitHub serves an organization "o" of 101 public repositories, so that listing
// them takes two pages, plus a fork and the profile repository, which are left out.
// Repository r1 has a release and Go to count; r2 has nothing pushed yet; the rest have
// no release and an empty tarball.
func fakeGitHub(t *testing.T) *httptest.Server {
	t.Helper()
	type repo struct {
		ID      int64  `json:"id"`
		Name    string `json:"name"`
		Desc    string `json:"description"`
		Fork    bool   `json:"fork"`
		Branch  string `json:"default_branch"`
		Created string `json:"created_at"`
	}
	var all []repo
	for i := 1; i <= 101; i++ {
		all = append(all, repo{ID: int64(i), Name: fmt.Sprintf("r%d", i), Branch: "main", Created: "2026-01-02T03:04:05Z"})
	}
	all[0].Desc = "The first."
	all = append(all, repo{ID: 500, Name: "a-fork", Fork: true, Branch: "main", Created: "2026-01-02T03:04:05Z"},
		repo{ID: 501, Name: ".github", Branch: "main", Created: "2026-01-02T03:04:05Z"})
	pages := [][]repo{all[:100], all[100:]}

	r1 := tarball(t, map[string]string{
		"a.go":               "package a\n\nfunc A() {}\n",
		"b_test.go":          "package a",
		"empty.go":           "",
		"README.md":          "not\ncounted\n",
		"vendor/v/v.go":      "package v\n",
		"x/testdata/t.go":    "package t\n",
		"cmd/tool/main.go":   "package main\nfunc main() {}\n",
		"notvendor/ok.go":    "package ok\n",
		"docs/example.go.md": "package x\n",
	})
	empty := tarball(t, nil)
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			http.Error(w, "no token", http.StatusUnauthorized)
			return
		}
		switch p := r.URL.Path; {
		case p == "/orgs/o/repos":
			if r.URL.Query().Get("type") != "public" || r.URL.Query().Get("per_page") != "100" {
				http.Error(w, "bad query", http.StatusBadRequest)
				return
			}
			page, err := strconv.Atoi(r.URL.Query().Get("page"))
			if err != nil {
				http.Error(w, "bad page", http.StatusBadRequest)
				return
			}
			body := []repo{}
			if page >= 1 && page <= len(pages) {
				body = pages[page-1]
			}
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Error(err)
			}
		case p == "/repos/o/r1/releases/latest":
			write(t, w, []byte(`{"tag_name": "v1.2.3"}`))
		case strings.HasSuffix(p, "/releases/latest"):
			http.NotFound(w, r)
		case p == "/repos/o/r1/tarball/main":
			write(t, w, r1)
		case p == "/repos/o/r2/tarball/main":
			http.NotFound(w, r)
		case strings.HasSuffix(p, "/tarball/main"):
			write(t, w, empty)
		default:
			http.Error(w, "unexpected "+p, http.StatusTeapot)
		}
	}))
}

// write writes body to w, as a handler does, failing the test if it can't.
func write(t *testing.T, w io.Writer, body []byte) {
	t.Helper()
	if _, err := w.Write(body); err != nil {
		t.Error(err)
	}
}

func TestReposReadsEveryPageReleasesAndLines(t *testing.T) {
	srv := fakeGitHub(t)
	defer srv.Close()
	c := client{api: srv.URL, token: "tok", http: srv.Client()}
	repos, err := c.repos(context.Background(), "o")
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 101 {
		t.Fatalf("got %d repositories, want 101", len(repos))
	}
	want := register.Repo{ID: 1, Name: "r1", Description: "The first.", Started: "2026-01-02",
		Branch: "main", Release: "v1.2.3", Lines: 3 + 1 + 0 + 2 + 1}
	if !reflect.DeepEqual(repos[0], want) {
		t.Errorf("r1 = %+v, want %+v", repos[0], want)
	}
	if r := repos[1]; r.Name != "r2" || r.Lines != 0 || r.Release != "" {
		t.Errorf("r2, with nothing pushed = %+v, want no lines and no release", r)
	}
	for _, r := range repos {
		if r.Name == "a-fork" || r.Name == ".github" {
			t.Errorf("repos includes %s", r.Name)
		}
	}
}

func TestReposFailsOnAnyOtherStatus(t *testing.T) {
	srv := fakeGitHub(t)
	defer srv.Close()
	c := client{api: srv.URL, token: "wrong", http: srv.Client()}
	if _, err := c.repos(context.Background(), "o"); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("repos = %v, want a 401 error", err)
	}
}

func TestCountLines(t *testing.T) {
	for in, want := range map[string]int{
		"":                         0,
		"one":                      1,
		"one\n":                    1,
		"one\ntwo":                 2,
		"\n\n":                     2,
		strings.Repeat("x\n", 1e5): 1e5,
	} {
		got, err := countLines(strings.NewReader(in))
		if err != nil || got != want {
			t.Errorf("countLines(%.20q) = %d, %v; want %d", in, got, err, want)
		}
	}
}
