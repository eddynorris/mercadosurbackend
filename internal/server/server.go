package server

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	httpSwagger "github.com/swaggo/http-swagger"
	
	"github.com/mercadosur/mercadosur-app/internal/config"
	"github.com/mercadosur/mercadosur-app/internal/handler"
	appmiddleware "github.com/mercadosur/mercadosur-app/internal/middleware"
	"github.com/mercadosur/mercadosur-app/internal/repository"
	"github.com/mercadosur/mercadosur-app/internal/service"
	"github.com/mercadosur/mercadosur-app/docs"
	"github.com/rs/zerolog"
	"github.com/supabase-community/supabase-go"
)

type Server struct {
	config *config.Config
	logger *zerolog.Logger
	router *chi.Mux
	server *http.Server
}

func New(cfg *config.Config, logger *zerolog.Logger) *Server {
	s := &Server{
		config: cfg,
		logger: logger,
		router: chi.NewRouter(),
	}

	s.setupMiddleware()
	s.setupRoutes()
	s.setupServer()

	return s
}

func (s *Server) setupMiddleware() {
	// CORS
	s.router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Request ID
	s.router.Use(chimiddleware.RequestID)

	// Logger
	s.router.Use(zerologMiddleware(s.logger))

	// Recoverer
	s.router.Use(chimiddleware.Recoverer)

	// Timeout
	s.router.Use(chimiddleware.Timeout(60 * time.Second))

	// Real IP
	s.router.Use(chimiddleware.RealIP)
}

func (s *Server) setupRoutes() {
	// Health check
	s.router.Get("/health", s.healthCheck)

	// Swagger
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "api.mercadosur.com"
	docs.SwaggerInfo.BasePath = "/api/v1"
	s.router.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	// API v1 routes
	s.router.Route("/api/v1", func(r chi.Router) {
		s.setupAPIRoutes(r)
	})
}

func (s *Server) setupAPIRoutes(r chi.Router) {
	// Inicializar Supabase client
	supabaseClient, err := supabase.NewClient(s.config.Supabase.URL, s.config.Supabase.AnonKey, nil)
	if err != nil {
		s.logger.Fatal().Err(err).Msg("Failed to create Supabase client")
	}

	// Inicializar repositorios
	userRepo := repository.NewUserRepository(supabaseClient)
	storeRepo := repository.NewStoreRepository(supabaseClient)

	// Inicializar servicios
	userService := service.NewUserService(userRepo, s.logger)
	storeService := service.NewStoreService(storeRepo, s.logger)

	// Inicializar handlers
	userHandler := handler.NewUserHandler(userService, s.logger)
	storeHandler := handler.NewStoreHandler(storeService, s.logger)
	authHandler := handler.NewAuthHandler(userService, s.config.JWT.Secret, s.logger)

	// Auth routes
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
		r.Post("/refresh", authHandler.RefreshToken)
	})

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(appmiddleware.AuthMiddleware(s.config.JWT.Secret))

		// User routes
		r.Route("/users", func(r chi.Router) {
			r.Get("/", userHandler.ListUsers)
			r.Post("/", userHandler.CreateUser)
			r.Get("/{id}", userHandler.GetUser)
			r.Put("/{id}", userHandler.UpdateUser)
			r.Delete("/{id}", userHandler.DeleteUser)
		})

		// Store routes
		r.Route("/stores", func(r chi.Router) {
			r.Get("/", storeHandler.ListStores)
			r.Post("/", storeHandler.CreateStore)
			r.Get("/{id}", storeHandler.GetStore)
			r.Put("/{id}", storeHandler.UpdateStore)
			r.Delete("/{id}", storeHandler.DeleteStore)
		})
	})
}

func (s *Server) setupServer() {
	s.server = &http.Server{
		Addr:         ":" + s.config.Server.Port,
		Handler:      s.router,
		ReadTimeout:  s.config.Server.ReadTimeout,
		WriteTimeout: s.config.Server.WriteTimeout,
		IdleTimeout:  s.config.Server.IdleTimeout,
	}
}

func (s *Server) Start() error {
	s.logger.Info().Str("port", s.config.Server.Port).Msg("Starting HTTP server")
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info().Msg("Shutting down HTTP server")
	return s.server.Shutdown(ctx)
}

func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"version":   "1.0.0",
	})
}

// Middleware personalizado para zerolog
func zerologMiddleware(logger *zerolog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			
			ww := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
			
			defer func() {
				logger.Info().
					Str("method", r.Method).
					Str("path", r.URL.Path).
					Str("remote_addr", r.RemoteAddr).
					Str("user_agent", r.UserAgent()).
					Int("status", ww.Status()).
					Int("bytes", ww.BytesWritten()).
					Dur("duration", time.Since(start)).
					Msg("HTTP request")
			}()

			next.ServeHTTP(ww, r)
		})
	}
}