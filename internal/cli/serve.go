package cli

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/server"
	"github.com/spf13/cobra"
)

func serveCommand(f *feedback) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "serve [file]",
		Short:   "Serve CVs and PDF downloads",
		Long:    "Serve the default CV (resume.yaml) at http://127.0.0.1:8080/ unless publications are configured. A file replaces all publications for this run, without inheriting expiry or per-publication download settings. Use publications: [] to disable all routes. The built-in ascii and unicode templates serve plain text. With Chromium, append /download to the CV URL or use Download PDF on HTML pages. Downloads default to on. Set server.download globally or download per publication. Restart to pick up changes unless --watch is set. Host and port changes always require a restart.",
		Example: "  myresume serve\n  myresume serve --watch --open\n  myresume serve dev.yaml --slug /dev --download=false --port 8081",
		Args:    cobra.MaximumNArgs(1),
		RunE:    func(cmd *cobra.Command, args []string) error { return runServe(cmd, f, args, openBrowser) },
	}
	cmd.Flags().String("template", "", "Override the template for all publications")
	cmd.Flags().String("slug", "", "Set the URL path for a single publication (e.g. /dev)")
	cmd.Flags().String("host", "", "Override the listen host (use 127.0.0.1 for local access)")
	cmd.Flags().Bool("download", true, "Override PDF downloads for all publications (use --download=false to disable)")
	cmd.Flags().Bool("cache", true, "Override PDF caching (use --cache=false to disable)")
	cmd.Flags().Bool("open", false, "Open the homepage or first active publication in the default browser")
	cmd.Flags().Int("port", 0, "Override the configured HTTP port (1-65535)")
	cmd.Flags().Bool("watch", false, "Check for changes every second and refresh open HTML pages")
	return cmd
}

// net/http's internal diagnostics may include request data.
type httpErrors struct{ logger *log.Logger }

func (e httpErrors) Write(data []byte) (int, error) {
	e.logger.Print("HTTP server error (request details withheld)")
	return len(data), nil
}

func loadServe(cmd *cobra.Command, cwd string, args []string) (config.Workspace, error) {
	flags := cmd.Flags()
	file, _ := flags.GetString("config")
	overrides := map[string]string{}
	if len(args) == 1 {
		overrides["resume.default"] = args[0]
	}
	for _, name := range []string{"host", "port", "download", "cache"} {
		if flags.Changed(name) {
			overrides["server."+name] = flags.Lookup(name).Value.String()
		}
	}
	if flags.Changed("template") {
		overrides["templates.default"], _ = flags.GetString("template")
	}
	w, err := config.Load(cwd, file, overrides)
	if err != nil {
		return w, err
	}
	if len(args) == 1 {
		w.UseDefaultPublication()
	}
	if flags.Changed("slug") {
		if len(w.Publications) != 1 {
			return w, errors.New("--slug requires exactly one publication")
		}
		w.Publications[0].Path, _ = flags.GetString("slug")
	}
	return w, nil
}

func runServe(cmd *cobra.Command, f *feedback, args []string, open func(string) error) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	load := func() (config.Workspace, error) { return loadServe(cmd, cwd, args) }
	w, err := load()
	if err != nil {
		return err
	}
	logger := log.New(cmd.ErrOrStderr(), "", 0)
	available := chromium.Available()
	watch, _ := cmd.Flags().GetBool("watch")
	handler, err := server.New(w, chromium.PDF, available, logger, watch)
	if err != nil {
		return err
	}
	address := net.JoinHostPort(w.Server.Host, strconv.Itoa(w.Server.Port))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
	defer stop()
	srv := &http.Server{
		Handler:           handler,
		ErrorLog:          log.New(httpErrors{logger}, "", 0),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	handler.Level = f.level
	if f.level < slog.LevelError {
		f.serveStatus(w, address, watch, available)
		handler.LogDetails()
		f.separate()
	}
	var opened chan error
	if autoOpen, _ := cmd.Flags().GetBool("open"); autoOpen {
		if url := browserURL(listener.Addr().(*net.TCPAddr), w.Publications); url != "" {
			// Some launchers wait for the browser to exit.
			opened = make(chan error, 1)
			go func() { opened <- open(url) }()
		}
	}
	if watch {
		go handler.Watch(ctx, load)
	}
	go func() {
		select {
		case err := <-opened:
			if err != nil && f.level < slog.LevelError {
				logger.Print("Warning: could not open the default browser")
			}
			<-ctx.Done()
		case <-ctx.Done():
		}
		_ = srv.Close()
	}()
	if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (f *feedback) serveStatus(w config.Workspace, address string, watch, pdf bool) {
	listen := "http://" + address
	if ip := net.ParseIP(w.Server.Host); ip != nil && ip.IsUnspecified() {
		listen += " (all interfaces)"
	}
	rows := [][2]string{
		{"Address", listen},
		{"Configuration", configLabel(w)},
		{"Publications", strconv.Itoa(len(w.Publications))},
		{"PDF cache", strconv.FormatBool(w.Server.Cache)},
		{"Watch", strconv.FormatBool(watch)},
		{},
	}
	now := time.Now()
	var active, enabled, hasOpenEnd bool
	for _, p := range w.Publications {
		status := "active, no expiry"
		if !p.ExpiresAt.IsZero() {
			status = "active through " + p.ExpiresAt.AddDate(0, 0, -1).Format(time.DateOnly) + " UTC"
		} else {
			hasOpenEnd = true
		}
		if server.Expired(p.ExpiresAt, now) {
			status = "expired"
		} else {
			active = true
			if !p.Download {
				status += ", PDF downloads disabled"
			} else if pdf {
				status += ", PDF " + server.DownloadPath(p.Path)
			}
			enabled = enabled || p.Download
		}
		rows = append(rows, [2]string{p.Path, p.Template + " (" + status + ")"})
	}
	downloads := "Available on demand. Append /download to the CV URL."
	if !active {
		downloads = "No active publications."
	} else if !enabled {
		downloads = "Disabled for all active publications."
	} else if !pdf {
		downloads = "Unavailable. Published CVs remain available. Run myresume setup for PDF."
	}
	rows = append(rows, [2]string{}, [2]string{"PDF downloads", downloads})
	if f.level == slog.LevelDebug {
		rows = append(rows, [2]string{"Chromium", fmt.Sprintf("%s (installed: %t)", chromium.Version, pdf)})
		if watch {
			rows = append(rows, [2]string{"Polling", "Configuration and local files every second"})
		}
	}
	f.block("Your server is ready!", rows...)
	if !watch {
		f.tip(f.commandTip("Update served CVs when files change with ", "serve --watch"))
	} else {
		var tips []string
		if len(w.Publications) < 2 {
			tips = append(tips, "Use publications in your configuration to serve multiple CVs.")
		}
		if hasOpenEnd {
			tips = append(tips, "Set expires on a publication to limit how long it stays online.")
		}
		f.tip(tips...)
	}
}
