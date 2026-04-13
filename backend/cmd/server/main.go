package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"fleet-monitor/backend/internal/config"
	"fleet-monitor/backend/internal/db"
	"fleet-monitor/backend/internal/httpapi"
	"fleet-monitor/backend/internal/repository"
	"fleet-monitor/backend/internal/service"
	"fleet-monitor/backend/internal/simulator"
	"fleet-monitor/backend/internal/ws"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, cfg.MigrationsPath); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	repo := repository.New(pool)
	if err := repo.SeedVehicles(ctx, simulator.DefaultVehicles()); err != nil {
		log.Fatalf("seed vehicles: %v", err)
	}

	hub := ws.NewHub()
	go hub.Run(ctx)

	fleetService := service.NewFleetService(cfg, repo, hub)
	go simulator.New(cfg, repo, fleetService).Run(ctx)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: httpapi.NewRouter(fleetService, hub),
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown server: %v", err)
		}
	}()

	log.Printf("backend listening on :%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %v", err)
	}
}
