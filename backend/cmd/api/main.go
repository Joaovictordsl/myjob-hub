// Comando api sobe a API REST do MyJob Hub.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"myjob-hub/backend/internal/applications"
	"myjob-hub/backend/internal/companies"
	"myjob-hub/backend/internal/platform/config"
	"myjob-hub/backend/internal/platform/database"
	"myjob-hub/backend/internal/platform/httpx"
	"myjob-hub/backend/internal/resumes"
	"myjob-hub/backend/internal/submissions"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api encerrada com erro", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()

	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		return err
	}

	// Montagem dos módulos: cada um recebe só o que precisa.
	companySvc := companies.NewService(db)
	applicationSvc := applications.NewService(applications.NewPostgresStore(db), companySvc)
	resumeSvc := resumes.NewService(resumes.NewPostgresStore(db), applicationSvc)

	submissionSvc := submissions.NewService(submissions.NewPostgresStore(db), applicationSvc, resumeSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			httpx.JSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db down"})
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	companySvc.Routes(mux)
	applicationSvc.Routes(mux)
	resumeSvc.Routes(mux)
	submissionSvc.Routes(mux)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpx.Logger(httpx.CORS(cfg.CORSOrigin, mux)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("api ouvindo", "addr", cfg.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("desligando")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
