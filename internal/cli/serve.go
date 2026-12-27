package cli

import (
	"context"
	"errors"
	"fmt"
	"log"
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

func serveCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "serve",
		Short:   "Serve CVs and PDF downloads",
		Long:    "Serve the default CV (resume.yaml) at http://127.0.0.1:8080/ unless publications are configured. Use publications: [] to disable all routes. Append /download for a PDF. Restart to pick up changes unless --watch is set. Host and port changes always require a restart.",
		Example: "  myresume serve\n  myresume serve --watch --port 8081",
		Args:    cobra.NoArgs,
		RunE:    runServe,
	}
	cmd.Flags().Int("port", 0, "Override the configured HTTP port (1-65535)")
	cmd.Flags().Bool("watch", false, "Reload changed publications every second")
	return cmd
}

func runServe(cmd *cobra.Command, _ []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	file, _ := cmd.Flags().GetString("config")
	overrides := map[string]string{}
	if cmd.Flags().Changed("port") {
		port, _ := cmd.Flags().GetInt("port")
		overrides["server.port"] = strconv.Itoa(port)
	}
	load := func() (config.Workspace, error) { return config.Load(cwd, file, overrides) }
	w, err := load()
	if err != nil {
		return err
	}
	logger := log.New(cmd.ErrOrStderr(), "", 0)
	handler, err := server.New(w, chromium.PDF, logger)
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
		ErrorLog:          logger,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	if watch, _ := cmd.Flags().GetBool("watch"); watch {
		go handler.Watch(ctx, load)
	}
	if quiet, _ := cmd.Flags().GetBool("quiet"); !quiet {
		fmt.Fprintf(cmd.ErrOrStderr(), "Serving on http://%s\n", address)
	}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
