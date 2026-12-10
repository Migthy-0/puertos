// Command puertos is a local web app that shows which processes are
// listening on the machine and lets you stop them.
package main

import (
	"flag"
	"log"
	"net/http"

	"openports/internal/server"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8787", "address to listen on (always local)")
	flag.Parse()

	srv := server.New()
	log.Printf("puertos: listening on http://%s", *addr)
	if err := http.ListenAndServe(*addr, srv); err != nil {
		log.Fatal(err)
	}
}
