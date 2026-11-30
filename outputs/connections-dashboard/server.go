// Command server serves the local connection dashboard mock on loopback only.
package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	assets := http.FileServer(http.Dir("."))
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/harness.html", http.StatusTemporaryRedirect)
			return
		}
		switch r.URL.Path {
		case "/harness.html", "/styles.css", "/app.js":
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			assets.ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})
	server := &http.Server{Addr: "127.0.0.1:4173", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Print("Local connections mock: http://127.0.0.1:4173/harness.html")
	log.Fatal(server.ListenAndServe())
}
