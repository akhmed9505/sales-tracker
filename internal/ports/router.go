package ports

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/akhmed9505/sales-tracker/internal/config"
	rest "github.com/akhmed9505/sales-tracker/internal/ports/rest/items"
	render_handler "github.com/akhmed9505/sales-tracker/internal/ports/rest/render"

	"github.com/gin-contrib/cors"
	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/ginext"
)

type Server struct {
	logger zerolog.Logger
	server *ginext.Engine
	cfg    config.Config
}

func NewServer(cfg *config.Config, logger zerolog.Logger, h rest.ItemHandler, rend render_handler.HandlerRender, analysticService rest.AnalyticsHandler) *Server {
	handler := rest.NewHandler(logger, h, analysticService)
	render := render_handler.NewHandler(rend)
	r := InitRouter(handler, render)
	return &Server{
		server: r,
		cfg:    *cfg,
	}
}

func InitRouter(h *rest.Handler, rend *render_handler.Handler) *ginext.Engine {
	r := ginext.New()

	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:8080"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"}
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	config.AllowCredentials = true
	r.Use(cors.New(config))
	r.Use(ginext.Logger())
	r.Use(ginext.Recovery())
	/* docsURL := ginSwagger.URL("http://localhost:8080/swagger/doc.json")
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, docsURL))
	*/
	r.GET("/", rend.HomeHandler)
	r.POST("/items", h.Create)
	r.GET("/items", h.GetAll)
	r.PUT("/items/:id", h.Update)
	r.GET("/items/:id", h.Get)
	r.DELETE("/items/:id", h.Delete)
	r.GET("/analytics/sum", h.Sum)
	r.GET("/analytics/avg", h.Avg)
	r.GET("/analytics/count", h.Count)
	r.GET("/analytics/median", h.Median)
	r.GET("/analytics/percentile", h.Percentile)
	r.GET("/analytics/aggregate", h.Aggregate)

	return r
}

func (s *Server) Run(ctx context.Context) error {
	errChan := make(chan error, 1)
	srv := &http.Server{
		Addr:    ":" + s.cfg.Http.Port,
		Handler: s.server,
	}
	go func() {
		s.logger.Info().Str("port", s.cfg.Http.Port).Msg("Starting listening")
		err := srv.ListenAndServe()

		if err != nil && err != http.ErrServerClosed {
			s.logger.Error().Err(err).Msg("Server failed to start")
			errChan <- fmt.Errorf("ListenAndServe error: %w", err)
		} else {
			errChan <- nil
		}
	}()

	select {
	case <-ctx.Done():
		s.logger.Info().Str("reason", ctx.Err().Error()).Msg("Shutting down the server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			s.logger.Error().Err(err).Msg("Server forced to shutdown")
			return err
		}
		s.logger.Info().Msg("Server stopped gracefully")
		return nil
	case err := <-errChan:
		if err != nil {
			s.logger.Error().Err(err).Msg("HttpServer failed")
			return err
		}
		s.logger.Info().Msg("HttpServer stopped gracefully (without external signal).")
		return nil
	}
}
