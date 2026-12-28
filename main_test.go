package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"

	"github.com/google/go-github/v60/github"
)

func TestReport(t *testing.T) {
	for _, tc := range []struct{ user, org, path, kind string }{
		{"example", "", "/users/example/repos", "owner"},
		{"", "example", "/orgs/example/repos", "all"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			var paths []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				paths = append(paths, r.URL.Path)
				if r.URL.Path != tc.path {
					_, _ = fmt.Fprint(w, "[]")
					return
				}
				if r.URL.Query().Get("type") != tc.kind {
					t.Errorf("unexpected repository type: %s", r.URL)
				}
				name := "first"
				if len(paths) == 1 {
					w.Header().Set("Link", `<https://api.github.com/repos?page=2>; rel="next"`)
				} else {
					if r.URL.Query().Get("page") != "2" {
						t.Errorf("expected page 2, got %s", r.URL)
					}
					name = "second"
				}
				_, _ = fmt.Fprintf(w, `[{"name":%q,"archived":false,"fork":false,"private":false,"is_template":false}]`, name)
			}))
			defer server.Close()
			client := github.NewClient(server.Client())
			client.BaseURL, _ = url.Parse(server.URL + "/")
			if err := report(t.Context(), client, tc.user, tc.org); err != nil {
				t.Fatal(err)
			}
			want := []string{tc.path, tc.path, "/repos/example/first/issues", "/repos/example/second/issues"}
			if !slices.Equal(paths, want) {
				t.Errorf("got %v, want %v", paths, want)
			}
		})
	}
}
