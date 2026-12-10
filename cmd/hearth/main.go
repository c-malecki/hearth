// Command hearth runs Hearth: the hub (web app, API and live stream), plus a few maintenance
// commands.
//
//	hearth [serve] [-addr 127.0.0.1:8080] [-data ./data]
//	hearth seed-demo -data DIR      fill a new data directory with a made-up household
//	hearth backup -data DIR
//	hearth version
//
// Everything else is configured in the app and kept in the database.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"hearth/internal/api"
	"hearth/internal/app"
	"hearth/internal/store"
	"hearth/internal/webui"
)

// version is set at build time: -ldflags "-X main.version=…".
var version = "dev"

func main() {
	args := os.Args[1:]
	cmd := "serve"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	var err error
	switch cmd {
	case "serve":
		err = serve(args)
	case "seed-demo":
		err = seedDemo(args)
	case "backup":
		err = backup(args)
	case "version":
		fmt.Println(version)
	default:
		err = fmt.Errorf("unknown command %q (serve, seed-demo, backup, version)", cmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "hearth:", err)
		os.Exit(1)
	}
}

// openData opens (creating) the data directory and its database.
func openData(ctx context.Context, dir string, log *slog.Logger) (*app.App, *store.DB, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, nil, err
	}
	db, err := store.Open(filepath.Join(dir, "hearth.db"))
	if err != nil {
		return nil, nil, err
	}
	a, err := app.New(ctx, db, dir, log)
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	return a, db, nil
}

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:8080", "address to listen on (keep it on localhost, or behind `tailscale serve`)")
	dir := fs.String("data", "data", "data directory: the database, photos and backups")
	fs.Parse(args)

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	a, db, err := openData(ctx, *dir, log)
	if err != nil {
		return err
	}
	defer db.Close()

	srv := api.New(a, log, webui.Files())
	srv.Version = version
	hs := &http.Server{
		Addr: *addr, Handler: srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 5 * time.Minute, WriteTimeout: 5 * time.Minute, IdleTimeout: 2 * time.Minute,
		BaseContext: func(_ net.Listener) context.Context { return ctx },
	}
	errc := make(chan error, 1)
	go func() { errc <- hs.ListenAndServe() }()
	log.Info("Hearth is running", "url", "http://"+*addr, "data", *dir, "version", version)
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shut, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := hs.Shutdown(shut); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func seedDemo(args []string) error {
	fs := flag.NewFlagSet("seed-demo", flag.ExitOnError)
	dir := fs.String("data", "", "an empty or new data directory to fill")
	fs.Parse(args)
	if *dir == "" {
		return errors.New("give the directory to fill: -data DIR")
	}
	if entries, err := os.ReadDir(*dir); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s isn't empty: seed-demo only fills a new data directory", *dir)
	}
	ctx := context.Background()
	a, db, err := openData(ctx, *dir, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err != nil {
		return err
	}
	defer db.Close()
	if err := a.SeedDemo(ctx); err != nil {
		return err
	}
	fmt.Printf("Filled %s with a made-up household. Pick anyone in the \"who's using this?\" picker.\n", *dir)
	return nil
}

func backup(args []string) error {
	fs := flag.NewFlagSet("backup", flag.ExitOnError)
	dir := fs.String("data", "data", "data directory")
	fs.Parse(args)
	ctx := context.Background()
	a, db, err := openData(ctx, *dir, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err != nil {
		return err
	}
	defer db.Close()
	name, err := a.Backup(ctx)
	if err == nil {
		fmt.Println(name)
	}
	return err
}
