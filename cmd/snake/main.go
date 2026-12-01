package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"simple_computer/computer"
	"simple_computer/io"
	"simple_computer/programs/snake"
)

//go:embed index.html
var indexHTML []byte

func main() {
	address := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	frames := make(chan io.Frame, 2)
	machine := computer.NewVisualComputer(frames)
	program, err := snake.Program()
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		if err := machine.RunInteractive(ctx, program, 500*time.Microsecond); err != nil {
			log.Printf("guest stopped: %v", err)
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/" {
			http.NotFound(response, request)
			return
		}
		response.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = response.Write(indexHTML)
	})
	mux.HandleFunc("/frame", func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(response).Encode(machine.Video.Snapshot())
	})
	mux.HandleFunc("/input", func(response http.ResponseWriter, request *http.Request) {
		value, parseErr := strconv.Atoi(request.URL.Query().Get("key"))
		if parseErr != nil || value < 1 || value > 4 {
			http.Error(response, "key must be 1, 2, 3, or 4", http.StatusBadRequest)
			return
		}
		machine.Keyboard.Push(io.KeyPress{Value: value, IsDown: true})
		response.WriteHeader(http.StatusNoContent)
	})

	server := &http.Server{Addr: *address, Handler: mux}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	fmt.Println("Snake is running on the simulated computer.")
	fmt.Printf("Open http://localhost%s in a browser.\n", *address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
