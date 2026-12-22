// Пример сервиса на go-webserver: четыре ручки заметок, одна из них закрыта ключом.
package main

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	webserver "github.com/paas-arch/go-webserver"

	createSchema "example/internal/generated/api/schema/notes_create_post"
	getSchema "example/internal/generated/api/schema/notes_get"
	listSchema "example/internal/generated/api/schema/notes_list"
	removeSchema "example/internal/generated/api/schema/notes_remove_delete"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	port := int64(8080)
	if v := os.Getenv("PORT"); v != "" {
		p, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return fmt.Errorf("PORT: %w", err)
		}
		port = p
	}
	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		return fmt.Errorf("API_KEY is not set: notes.remove would be open to everyone")
	}

	notes := &store{}

	srv, err := webserver.NewServer(
		webserver.WithRecommendedSettings(webserver.RecommendedSettings{Port: port, Logger: logger{}}),
		webserver.WithHandler(createSchema.Handle(createNote{notes})),
		webserver.WithHandler(listSchema.Handle(listNotes{notes})),
		webserver.WithHandler(getSchema.Handle(getNote{notes})),
		webserver.WithHandler(removeSchema.Handle(removeNote{notes})),
		// Middleware навешивается по пути ручки из сгенерированного пакета: удаление — только с ключом.
		webserver.WithPatternMW(func(pattern string, next http.Handler) http.Handler {
			if pattern == removeSchema.HandlerPath {
				return requireAPIKey(apiKey, next)
			}
			return next
		}),
	)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	slog.Info("api started", "port", port)

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func requireAPIKey(key string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Api-Key")), []byte(key)) != 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"status":"error","message":"unauthorized"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// logger — то, что сервер просит от логгера: записать пойманную панику.
type logger struct{}

func (logger) Error(ctx context.Context, args ...any) {
	slog.ErrorContext(ctx, fmt.Sprint(args...))
}
