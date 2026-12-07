// thincloud-console: a zero-install, offline, cross-platform local MySQL
// console for restricted cloud desktops. The relay binary embeds the static
// frontend and talks the MySQL protocol through the pure-Go driver.
package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"

	"github.com/18710603308/thincloud-console/internal/config"
	"github.com/18710603308/thincloud-console/internal/server"
)

//go:embed web/static
var staticEmbed embed.FS

func main() {
	host := flag.String("host", envOr("THINCLOUD_HOST", "127.0.0.1"), "bind host (loopback only)")
	port := flag.Int("port", envInt("THINCLOUD_PORT", 8765), "bind port")
	flag.Parse()

	store := config.New()
	staticFS, err := fs.Sub(staticEmbed, "web/static")
	if err != nil {
		log.Fatal(err)
	}
	srv := server.New(store, staticFS)

	addr := fmt.Sprintf("%s:%d", *host, *port)
	ctx, stop := signalContext()
	defer stop()

	go func() {
		url := "http://" + addr
		log.Printf("thincloud-console listening on %s", url)
		openBrowser(url)
	}()

	if err := srv.ListenAndServe(ctx, addr); err != nil {
		log.Fatal(err)
	}
}

func signalContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		cancel()
	}()
	return ctx, cancel
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

// openBrowser launches the default browser; failures are non-fatal.
func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
