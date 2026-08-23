package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/LYH2263/go-slotbroker"
	"github.com/LYH2263/go-slotbroker/internal/api"
)

func main() {
	addr := flag.String("addr", ":8224", "listen address")
	web := flag.String("web", "web", "static web root")
	flag.Parse()

	brk, err := slotbroker.New(slotbroker.Options{SweepEvery: 3 * time.Second})
	if err != nil {
		log.Fatal(err)
	}
	defer brk.Close()

	pol := slotbroker.DefaultPoolPolicy()
	_ = brk.RegisterPool("default", 8, pol)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go brk.StartSweeper(ctx)

	srv := &api.Server{Broker: brk, WebDir: *web}
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		cancel()
	}()

	log.Printf("资源槽位经纪 listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, srv.Handler()))
}
