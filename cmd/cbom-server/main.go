// cbom-server - ingest/query API for crypto-BOM reports.
//
//	cbom-server [-addr :8080] [-data ./data]
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/rahulbakkatatla/crypto-audit/internal/server"
	"github.com/rahulbakkatatla/crypto-audit/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	data := flag.String("data", "./data", "storage dir for submitted reports")
	flag.Parse()

	st, err := store.NewFileStore(*data)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("cbom-server listening on %s (data: %s)", *addr, *data)
	log.Fatal(http.ListenAndServe(*addr, server.New(st).Handler()))
}
