package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mercadosur/mercadosur-app/internal/config"
	"github.com/mercadosur/mercadosur-app/internal/server"
	"github.com/rs/zerolog"
)

// @title MercadoSur API
// @version 1.0
// @description Backend API para el Sistema Operativo del Comercio Local
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url https://mercadosur.com/support
// @contact.email support@mercadosur.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host api.mercadosur.com
// @BasePath /api/v1

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	// Configurar logger
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()

	// Cargar configuración
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Crear servidor
	srv := server.New(cfg, &logger)

	// Iniciar servidor en goroutine
	go func() {
		logger.Info().Str("port", cfg.Server.Port).Msg("Starting server")
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	// Esperar señal de interrupción
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info().Msg("Shutting down server...")

	// Graceful shutdown con timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	logger.Info().Msg("Server exited")
}