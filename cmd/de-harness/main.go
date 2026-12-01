// Command de-harness checks local connections and serves the Data Engineering preview.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jeisenman/q2_bench/harnessapp"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:4174", "loopback IP and port for the mock preview")
	connections := flag.String("mcp-config", ".mcp.json", "MCP connections to check")
	goalPath := flag.String("goal-db", "var/harness/daily-goals.sqlite3", "local SQLite daily goal database")
	zone := flag.String("timezone", "America/New_York", "IANA time zone for daily goals")
	goal := flag.String("set-goal", "", "save today's goal and exit")
	checkOnly := flag.Bool("check-only", false, "run startup checks and exit without serving the preview")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatal("unexpected arguments; use --addr 127.0.0.1:4174")
	}
	location, err := time.LoadLocation(*zone)
	if err != nil {
		log.Fatal("invalid goal time zone: select an IANA time zone such as America/New_York")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db := goalDB{path: *goalPath}
	day := time.Now().In(location)
	if *goal != "" {
		if err := db.save(ctx, day, *goal); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("[✓] Daily goal saved for %s\n", day.Format(time.DateOnly))
		return
	}
	if *checkOnly {
		runStartup(ctx, os.Stdout, *connections, db, day)
		return
	}
	if err := validateAddress(*addr); err != nil {
		log.Fatal(err)
	}
	if err := serve(ctx, *addr, func() {
		runStartup(ctx, os.Stdout, *connections, db, day)
	}); err != nil {
		log.Fatal(err)
	}
}

func runStartup(ctx context.Context, out io.Writer, config string, db goalDB, day time.Time) {
	fmt.Fprintln(out, "[ ] Connections --> [ ] Daily goal --> [ ] Prioritize")
	stages := []string{logConnections(ctx, out, config)}
	stages = append(stages, logGoals(ctx, out, db, day)...)
	fmt.Fprintln(out, strings.Join(stages, " --> "))
}

func validateAddress(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid --addr: use a loopback IP and port, such as 127.0.0.1:4174")
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("invalid --addr host: use a loopback IP, such as 127.0.0.1 or [::1]")
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return fmt.Errorf("invalid --addr port: use a number from 1 through 65535")
	}
	return nil
}

func serve(ctx context.Context, addr string, startup func()) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("cannot start preview: %w; choose another loopback port with --addr", err)
	}
	defer listener.Close()
	startup()
	if ctx.Err() != nil {
		return nil
	}
	server := &http.Server{
		Handler: harnessapp.Handler(), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second,
		IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10,
	}
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := server.Shutdown(shutdown); err != nil {
				_ = server.Close()
			}
		case <-done:
		}
	}()
	defer close(done)
	log.Printf("Mock preview available at http://%s; real execution is disabled", listener.Addr())
	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("preview server failed: %w", err)
	}
	return nil
}
