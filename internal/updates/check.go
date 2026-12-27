// Package updates checks development builds without downloading executables.
package updates

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

const api = "https://api.github.com/repos/mrkhme/myresume/"
const runs = "actions/workflows/ci.yml/runs?branch=main&event=push&status=success&per_page=1"

var revision = regexp.MustCompile("^[0-9a-f]{12}([0-9a-f]{28})?$")

// Check compares commits by ancestry so a local build ahead of CI is never
// mistaken for an outdated one.
func Check(ctx context.Context, client *http.Client, commit string) (string, error) {
	var result struct {
		Runs []struct {
			ID  int64  `json:"id"`
			SHA string `json:"head_sha"`
		} `json:"workflow_runs"`
	}
	if err := get(ctx, client, runs, &result); err != nil {
		return "", err
	}
	if len(result.Runs) == 0 {
		return "", fmt.Errorf("no successful main build found")
	}
	run := result.Runs[0]
	if run.ID <= 0 || len(run.SHA) != 40 || !revision.MatchString(run.SHA) {
		return "", fmt.Errorf("invalid build details from GitHub")
	}
	latest := fmt.Sprintf("dev-%s\nhttps://github.com/mrkhme/myresume/actions/runs/%d", run.SHA[:12], run.ID)
	if !revision.MatchString(commit) {
		return "Installed commit unknown. Latest successful build: " + latest, nil
	}
	if strings.HasPrefix(run.SHA, commit) {
		return "Up to date: dev-" + run.SHA[:12], nil
	}
	var comparison struct {
		Status string `json:"status"`
	}
	if err := get(ctx, client, "compare/"+commit+"..."+run.SHA+"?per_page=1", &comparison); err != nil {
		return "", err
	}
	switch comparison.Status {
	case "ahead":
		return "Newer build available: " + latest, nil
	case "behind":
		return "Installed commit is ahead of the latest successful build.", nil
	case "diverged":
		return "Different commit history. Latest successful build: " + latest, nil
	default:
		return "", fmt.Errorf("unexpected comparison from GitHub")
	}
}

func get(ctx context.Context, client *http.Client, path string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api+path, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub API: %s", resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(dst)
}
