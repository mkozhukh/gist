package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/charmbracelet/log"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mkozhukh/gist/internal/config"
	"github.com/mkozhukh/gist/internal/database"
	"github.com/mkozhukh/gist/internal/handlers"
	"github.com/mkozhukh/gist/internal/service"
	"github.com/spf13/cobra"
)

var (
	configFile string
	rootCmd    = &cobra.Command{
		Use:   "gist",
		Short: "A simple gist service for publishing markdown content",
		Run:   runServer,
	}
)

func init() {
	rootCmd.PersistentFlags().StringVarP(&configFile, "config", "c", "config.toml", "config file path")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal("Failed to execute command", "error", err)
	}
}

func runServer(cmd *cobra.Command, args []string) {
	cfg, err := config.Load(configFile)
	if err != nil {
		log.Fatal("Failed to load config", "error", err)
	}

	db, err := database.Connect(cfg.Database.Path)
	if err != nil {
		log.Fatal("Failed to connect to database", "error", err)
	}
	defer db.Close()

	gistRepo := database.NewGistRepository(db)
	treeRepo := database.NewTreeRepository(db)
	gistService := service.NewGistService(gistRepo, treeRepo, cfg.Server.BaseURL)
	gistHandler := handlers.NewGistHandler(gistService)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	r.Get("/favicon.ico", gistHandler.Favicon)
	r.Post("/tree", gistHandler.CreateTree)
	r.Get("/tree/{uid}", gistHandler.GetTree)
	r.Post("/", gistHandler.CreateGist)
	r.Get("/{uid}", gistHandler.GetGist)
	r.Get("/{uid}.md", gistHandler.GetGist)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: r,
	}

	go func() {
		log.Info("Starting server", "port", cfg.Server.Port, "base_url", cfg.Server.BaseURL)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown", "error", err)
	}

	log.Info("Server exited")
}
