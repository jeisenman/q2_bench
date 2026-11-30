// Command de-harness serves the local, mock-only Data Engineering preview.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jeisenman/q2_bench/harnessapp"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:4174", "loopback IP and port for the mock preview")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatal("unexpected arguments; use --addr 127.0.0.1:4174")
	}
	if err := validateAddress(*addr); err != nil {
		log.Fatal(err)
	}
	if err := serve(*addr); err != nil {
		log.Fatal(err)
	}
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

func serve(addr string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("cannot start preview: %w; choose another loopback port with --addr", err)
	}
	server := &http.Server{
		Handler: harnessapp.Handler(), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second,
		IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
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
