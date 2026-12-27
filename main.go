package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/darinaadil/assignment2/internal/server"
	"github.com/darinaadil/assignment2/internal/store"
	"github.com/darinaadil/assignment2/internal/worker"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pairs := store.NewStore[string, string]()
	app := server.New(pairs)
	workerDone := worker.Start(ctx, app.Requests, func() int {
		return len(pairs.Snapshot())
	})

	httpServer := &http.Server{Addr: ":8080", Handler: app.Handler()}

	go func() {
		log.Println("listening on :8080")
		err := httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done() // wait for Ctrl+C
	<-workerDone // wait for the worker to finish

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Println("shutdown:", err)
		return
	}
	log.Println("server stopped")
}
