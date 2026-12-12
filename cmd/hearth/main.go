// Command hearth runs Hearth: the hub (web app, API and live stream), plus a few maintenance
// commands.
//
//	hearth [serve] [-addr 127.0.0.1:8081] [-data ./data] [-mqtt :1883]
//	hearth seed-demo -data DIR      fill a new data directory with a made-up household
//	hearth admin -data DIR -person NAME   make NAME an admin with a new passphrase (typed in)
//	hearth backup -data DIR
//	hearth version
//
// Everything else is configured in the app and kept in the database.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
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
	case "admin":
		err = makeAdmin(args)
	case "backup":
		err = backup(args)
	case "version":
		fmt.Println(version)
	default:
		err = fmt.Errorf("unknown command %q (serve, seed-demo, admin, backup, version)", cmd)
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
	addr := fs.String("addr", "127.0.0.1:8081", "address to listen on (keep it on localhost, or behind `tailscale serve`)")
	dir := fs.String("data", "data", "data directory: the database, photos and backups")
	mqttAddr := fs.String("mqtt", ":1883", "address device nodes connect to over MQTT (on the home network); empty turns devices off")
	fs.Parse(args)

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	a, db, err := openData(ctx, *dir, log)
	if err != nil {
		return err
	}
	defer db.Close()

	if *mqttAddr != "" {
		// Devices are a part of the hub, not the whole: without the broker (the port is taken by
		// another hub, say) everything else still runs.
		if stopDevices, err := a.StartDevices(ctx, *mqttAddr); err != nil {
			log.Warn("devices are off: the MQTT broker couldn't start", "addr", *mqttAddr, "err", err)
		} else {
			defer stopDevices()
			log.Info("devices connect over MQTT", "addr", *mqttAddr)
		}
	}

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
	fmt.Printf("Filled %s with a made-up household. Sign in to the dashboard (/admin) as Sam with the passphrase %q.\n",
		*dir, app.DemoPassphrase)
	return nil
}

// makeAdmin makes someone an admin with a new passphrase: the way back in after a forgotten
// passphrase, or the way to set up a server without a browser on it.
func makeAdmin(args []string) error {
	fs := flag.NewFlagSet("admin", flag.ExitOnError)
	dir := fs.String("data", "data", "data directory")
	name := fs.String("person", "", "who becomes an admin (added as an adult if there's nobody of that name)")
	fs.Parse(args)
	if strings.TrimSpace(*name) == "" {
		return errors.New("say who: -person NAME")
	}
	pass, err := readPassphrase(fmt.Sprintf("New passphrase for %s: ", *name))
	if err != nil {
		return err
	}
	ctx := context.Background()
	a, db, err := openData(ctx, *dir, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err != nil {
		return err
	}
	defer db.Close()
	p, err := a.MakeAdmin(ctx, *name, pass)
	if err != nil {
		return err
	}
	fmt.Printf("%s is an admin. Sign in to the dashboard at /admin; their other sessions have ended.\n", p.Name)
	return nil
}

// readPassphrase reads a passphrase: typed twice, hidden, at a terminal; one line when piped.
func readPassphrase(prompt string) (string, error) {
	in := bufio.NewReader(os.Stdin)
	st, err := os.Stdin.Stat()
	if err != nil {
		return "", err
	}
	if st.Mode()&os.ModeCharDevice == 0 { // piped
		line, err := in.ReadString('\n')
		if err != nil && line == "" {
			return "", errors.New("no passphrase on standard input")
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	hidden := exec.Command("stty", "-echo")
	hidden.Stdin = os.Stdin
	if hidden.Run() == nil {
		defer func() {
			shown := exec.Command("stty", "echo")
			shown.Stdin = os.Stdin
			shown.Run()
		}()
	}
	ask := func(p string) (string, error) {
		fmt.Fprint(os.Stderr, p)
		line, err := in.ReadString('\n')
		fmt.Fprintln(os.Stderr)
		return strings.TrimRight(line, "\r\n"), err
	}
	first, err := ask(prompt)
	if err != nil {
		return "", err
	}
	again, err := ask("Again, to be sure: ")
	if err != nil {
		return "", err
	}
	if first != again {
		return "", errors.New("the two passphrases don't match")
	}
	return first, nil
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
