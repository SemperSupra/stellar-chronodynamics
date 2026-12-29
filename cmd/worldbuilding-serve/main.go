// Command worldbuilding-serve serves one synthetic history pair on IPv4 loopback.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SemperSupra/stellar-chronodynamics/internal/workbench"
	"github.com/SemperSupra/stellar-chronodynamics/internal/workbench/httpapi"
)

func main() {
	path := flag.String("history", "", "synthetic history JSON file")
	port := flag.Int("port", -1, "loopback port, 0 to allocate")
	flag.Parse()
	if *path == "" || *port < 0 || *port > 65535 || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	f, err := os.Open(*path)
	if err != nil {
		log.Fatal(err)
	}
	data, err := io.ReadAll(io.LimitReader(f, workbench.MaxHistory+1))
	f.Close()
	if err != nil {
		log.Fatal(err)
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatal(err)
	}
	addr := ln.Addr().String()
	handler, err := httpapi.New(data, addr)
	if err != nil {
		ln.Close()
		log.Fatal(err)
	}
	server := &http.Server{Handler: handler, ReadTimeout: 5*time.Second,
		WriteTimeout: 10*time.Second, IdleTimeout: 10*time.Second, MaxHeaderBytes: 8192}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- server.Serve(ln) }()
	fmt.Println("http://" + addr)
	select {
	case err := <-done:
		log.Fatal(err)
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Fatal(err)
		}
	}
}
