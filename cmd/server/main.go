// Command server hosts Wedgeball: the matches and the browser client.
package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/mathh1s/rls/internal/server"
)

func main() {
	address := ":" + cmp.Or(os.Getenv("PORT"), "8080")
	clientDir := cmp.Or(os.Getenv("CLIENT_DIR"), "client/dist")

	mux := http.NewServeMux()
	mux.Handle("GET /play", server.NewLobby())
	mux.Handle("GET /", http.FileServer(http.Dir(clientDir)))

	log.Printf("listening on %s", address)
	log.Fatal((&http.Server{Addr: address, Handler: mux, ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
}
