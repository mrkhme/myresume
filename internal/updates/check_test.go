package updates

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCheck(t *testing.T) {
	latest := strings.Repeat("a", 40)
	other := strings.Repeat("b", 40)
	for _, tc := range []struct{ name, commit, status, want string }{
		{"current", latest, "", "Up to date"},
		{"short", latest[:12], "", "Up to date"},
		{"unknown", "unknown", "", "Installed commit unknown"},
		{"newer", other, "ahead", "Newer build available: dev-" + latest[:12] + "\nhttps://github.com/mrkhme/myresume/actions/runs/42"},
		{"local ahead", other, "behind", "Installed commit is ahead"},
		{"diverged", other, "diverged", "Different commit history"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
				calls++
				want := api + runs
				body := fmt.Sprintf(`{"workflow_runs":[{"head_sha":%q,"id":42}]}`, latest)
				if calls == 2 {
					want = api + "compare/" + tc.commit + "..." + latest + "?per_page=1"
					body = fmt.Sprintf(`{"status":%q}`, tc.status)
				}
				if req.Method != "GET" || req.URL.String() != want {
					t.Fatalf("unexpected request %v", req.URL)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			got, err := Check(t.Context(), client, tc.commit)
			if err != nil || !strings.HasPrefix(got, tc.want) || (tc.status == "") != (calls == 1) {
				t.Fatalf("got %q, %v in %d calls", got, err, calls)
			}
		})
	}
}

func TestUnavailable(t *testing.T) {
	for _, body := range []string{"rate limit", "invalid json", `{"workflow_runs":[]}`, `{"workflow_runs":[{"id":42,"head_sha":"abc"}]}`} {
		client := &http.Client{Transport: roundTrip(func(*http.Request) (*http.Response, error) {
			code := 200
			if body == "rate limit" {
				code = 403
			}
			return &http.Response{StatusCode: code, Status: http.StatusText(code), Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		if msg, err := Check(t.Context(), client, "unknown"); err == nil || msg != "" {
			t.Errorf("%s: %q, %v", body, msg, err)
		}
	}
}
