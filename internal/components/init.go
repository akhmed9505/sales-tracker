package components

import (
	"context"
	"os"

	"github.com/akhmed9505/sales-tracker/internal/config"
	"github.com/akhmed9505/sales-tracker/internal/ports"
	serviceItem "github.com/akhmed9505/sales-tracker/internal/service/items"
	renderService "github.com/akhmed9505/sales-tracker/internal/service/render"
	postgres "github.com/akhmed9505/sales-tracker/internal/storage"

	"github.com/rs/zerolog"
)

type Components struct {
	logger     zerolog.Logger
	HttpServer *ports.Server
	Postgres   *postgres.Postgres
}

func InitComponents(ctx context.Context, cfg *config.Config, logger zerolog.Logger) (*Components, error) {
	logger.Info().Msg("Starting InitComponents...")

	postgres, err := postgres.NewPostgres(ctx, cfg)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to initialize Postgres")
		return nil, err
	}
	logger.Info().Msg("Postgres initialized successfully")

	cwd, err := os.Getwd()
	if err != nil {
		logger.Error().Err(err).Msg("Failed to get current working directory")
		return nil, err
	}
	logger.Info().Msgf("Current working directory: %s", cwd)

	render := renderService.NewRender(cwd+"/templates", logger)
	logger.Info().Msg("Render service initialized")

	service := serviceItem.NewService(postgres, postgres)
	logger.Info().Msg("Service layer initialized")

	httpServer := ports.NewServer(cfg, logger, service, render, service)
	logger.Info().Msg("HTTP server initialized")

	logger.Info().Msg("InitComponents completed successfully")
	return &Components{
		logger:     logger,
		HttpServer: httpServer,
		Postgres:   postgres,
	}, nil
}

func (c *Components) ShutdownAll() error {
	c.logger.Info().Msg("ShutdownAll: starting...")
	if err := c.Postgres.Close(); err != nil {
		c.logger.Error().Err(err).Msg("Error closing Postgres")
		return err
	}
	c.logger.Info().Msg("ShutdownAll: finished")
	return nil
}
