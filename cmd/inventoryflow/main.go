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

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/config"
	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/httpapi"
	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/service"
	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}
	repository, err := store.NewFile(cfg.DataFile)
	if err != nil {
		log.Fatalf("open repository: %v", err)
	}
	app, err := service.New(repository, nil, service.Config{ApprovalThreshold: cfg.ApprovalThreshold, AllowNegativeStock: cfg.AllowNegativeStock})
	if err != nil {
		log.Fatalf("create service: %v", err)
	}
	server := &http.Server{Addr: cfg.ListenAddress, Handler: httpapi.New(app).Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}()
	log.Printf("InventoryFlow listening on %s with data %s", cfg.ListenAddress, cfg.DataFile)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("serve: %v", err)
	}
}
