package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("/", HelloWorldHandle)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		fmt.Printf("Server is runing on: %s\n", srv.Addr)
		if err := http.ListenAndServe(srv.Addr, mux); err != nil {
			log.Fatalf("Server crashed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop
	fmt.Printf("Shutting down server...\n")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Forced shutdown: %v", err)
	}

	fmt.Println("Server stopped gracefully")
}

func HelloWorldHandle(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello world")
}
