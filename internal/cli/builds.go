package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
	"github.com/spf13/cobra"
)

type buildResult struct {
	config.Build
	page    render.Snapshot
	files   []output
	auto    bool
	elapsed time.Duration
	err     error
}

func parseFormats(cmd *cobra.Command) []string {
	if !cmd.Flags().Changed("format") {
		return nil
	}
	value, _ := cmd.Flags().GetString("format")
	formats := strings.Split(value, ",")
	for i := range formats {
		formats[i] = strings.TrimSpace(formats[i])
	}
	return formats
}

func selectBuilds(cmd *cobra.Command, w config.Workspace) ([]config.Build, error) {
	flags := cmd.Flags()
	if flags.Changed("name") {
		name, _ := flags.GetString("name")
		for _, b := range w.Builds {
			if b.Name == name {
				return []config.Build{b}, nil
			}
		}
		return nil, fmt.Errorf("unknown build %q", name)
	}
	if flags.Changed("template") || flags.Changed("format") {
		return []config.Build{{Template: w.Templates.Default, Formats: parseFormats(cmd)}}, nil
	}
	return w.Builds, nil
}

func planBuilds(w config.Workspace, builds []config.Build, available bool) ([]buildResult, error) {
	if len(builds) == 0 {
		builds = []config.Build{{Template: w.Templates.Default}}
	}
	results := make([]buildResult, len(builds))
	targets := map[string]string{}
	for i, b := range builds {
		auto := b.Formats == nil
		if auto {
			kind, err := render.TemplateType(b.Template, w.Templates.Directory)
			if err != nil {
				return nil, err
			}
			switch {
			case kind == "txt":
				b.Formats = []string{"txt"}
			case available:
				b.Formats = []string{"html", "pdf"}
			default:
				b.Formats = []string{"html"}
			}
		}
		if err := b.ValidateOutput(); err != nil {
			if b.Name == "" {
				return nil, err
			}
			return nil, fmt.Errorf("build %q: %w", b.Name, err)
		}
		r := &results[i]
		r.Build = b
		r.auto = auto
		for _, format := range b.Formats {
			name := b.Stem(w.Resume.Default) + "." + format
			if !config.SafeName(name) {
				return nil, fmt.Errorf("build %q: invalid output name %q", b.Name, name)
			}
			path := filepath.Join(w.Output.Directory, name)
			key := strings.ToLower(path)
			if other, ok := targets[key]; ok {
				return nil, fmt.Errorf("builds %q and %q both target %s", other, b.Name, path)
			}
			targets[key] = b.Name
			r.files = append(r.files, output{path: path})
		}
	}
	return results, nil
}

func (r buildResult) problem(err error) error {
	if r.Name != "" && err != nil {
		return fmt.Errorf("build %q: %w", r.Name, err)
	}
	return err
}

// Doctor uses the same preparation without launching a browser.
func prepareBuilds(ctx context.Context, w config.Workspace, doc map[string]any, results []buildResult, pdf bool) error {
	inputs := []string{w.ConfigFile, w.Resume.Default}
	var problems []error
	for i := range results {
		r := &results[i]
		start := time.Now()
		r.page, r.err = render.PrepareBuild(r.Template, w.Templates.Directory, w.Resume.Default, doc, r.Formats)
		inputs = append(inputs, r.page.Dependencies...)
		if r.err == nil {
			for j, format := range r.Formats {
				switch format {
				case "html":
					r.files[j].data = r.page.HTML
				case "md":
					r.files[j].data = r.page.Markdown
				case "txt":
					r.files[j].data = r.page.Text
				case "docx":
					r.files[j].data = r.page.DOCX
				case "pdf":
					if pdf {
						r.files[j].data, r.err = chromium.PDF(ctx, r.page.Print)
					}
				}
			}
		}
		r.elapsed = time.Since(start)
		if r.err != nil {
			problems = append(problems, r.problem(r.err))
		}
	}
	if len(problems) > 0 {
		return errors.Join(problems...)
	}
	for _, r := range results {
		for _, f := range r.files {
			if err := checkOutput(f.path, inputs...); err != nil {
				return r.problem(err)
			}
		}
	}
	return nil
}
