// Command agentd runs the Cyclotopus Deck local Web Cockpit:
// an HTTP/SSE server on 127.0.0.1 serving the embedded UI and the
// PTY session API. Everything stays on the user's machine.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"agent-room/internal/api"
)

// Version and BuildDate are injected at build time via -ldflags
// (see makefile). They default to a development build.
var (
	Version   = "dev"
	BuildDate = ""
)

func main() {
	addr := flag.String("addr", "127.0.0.1:7777", "local HTTP listen address and port")
	noOpen := flag.Bool("no-open", false, "start without automatically opening a browser tab")
	adaptersDir := flag.String("adapters", "adapters", "path to the .toml adapters directory (embedded assets if missing)")
	webDir := flag.String("web", "web", "path to the web UI directory (embedded assets if missing)")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		if BuildDate != "" {
			fmt.Printf("cyclotopus-deck %s (%s)\n", Version, BuildDate)
		} else {
			fmt.Printf("cyclotopus-deck %s\n", Version)
		}
		return
	}

	server, err := api.NewServer(*adaptersDir, *webDir)
	if err != nil {
		log.Fatalf("agentd: %v", err)
	}

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	url := "http://" + *addr
	quitKey := "Ctrl+C"
	if runtime.GOOS == "darwin" {
		quitKey = "Cmd+C"
	}
	log.Printf("Cyclotopus Deck %s em %s (%s para encerrar)", Version, url, quitKey)

	if !*noOpen {
		go func() {
			// Give the listener a moment to come up before opening.
			time.Sleep(300 * time.Millisecond)
			if err := openBrowser(url); err != nil {
				log.Printf("agentd: não foi possível abrir o navegador (%v); abra %s manualmente", err, url)
			}
		}()
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() { errCh <- httpServer.ListenAndServe() }()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("agentd: %v", err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Printf("agentd: shutdown: %v", err)
		}
	}
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}
