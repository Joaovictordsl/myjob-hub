// Comando mcp expõe o MyJob Hub como servidor MCP via stdio, para agentes
// como o Claude Code. O stdout é do protocolo: logs vão só para o stderr.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"myjob-hub/backend/internal/applications"
	"myjob-hub/backend/internal/companies"
	"myjob-hub/backend/internal/mcpserver"
	"myjob-hub/backend/internal/platform/config"
	"myjob-hub/backend/internal/platform/database"
	"myjob-hub/backend/internal/resumes"
	"myjob-hub/backend/internal/submissions"
)

func main() {
	if err := run(); err != nil {
		slog.Error("mcp encerrado com erro", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(ctx, config.Load().DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		return err
	}

	apps := applications.NewService(applications.NewPostgresStore(db), companies.NewService(db))
	cvs := resumes.NewService(resumes.NewPostgresStore(db), apps)
	subs := submissions.NewService(submissions.NewPostgresStore(db), apps, cvs)
	err = mcpserver.New(apps, cvs, subs).Run(ctx, &mcp.StdioTransport{})
	if ctx.Err() != nil {
		return nil // encerrado por sinal
	}
	return err
}
