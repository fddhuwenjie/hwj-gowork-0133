package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cryotransfer/internal/config"
	"cryotransfer/internal/db"
	"cryotransfer/internal/httpapi"
	"cryotransfer/internal/logger"
	"cryotransfer/internal/repository/sqlite"
	"cryotransfer/internal/service"
)

func main() {
	cfg := config.Load()
	logger.Init(cfg.LogLevel)
	log.Printf("starting server on port %s, db path %s", cfg.Port, cfg.DBPath)

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	// repositories
	repos := sqlite.NewRepositories(database)

	// services
	services := service.NewServices(repos, database)

	// background task runner
	bg := service.NewBackgroundRunner(services)
	go bg.Start(context.Background())

	// HTTP router
	router := httpapi.NewRouter(services, bg)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	log.Printf("server started")

	// graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("forced shutdown: %v", err)
	}
	bg.Stop()
	log.Println("server exited")
}
