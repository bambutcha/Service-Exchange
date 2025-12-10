package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"service-exchange/internal"
	"service-exchange/internal/config"
	"service-exchange/internal/blockchain"

	logger "github.com/Chelaran/yagalog"
)

func main() {
	log, err := logger.NewLogger()
	if err != nil {
		panic(err)
	}

	cfg := config.Load()
	
	log.Info("Config loaded: RPC_URL=%s, CONTRACT_ADDRESS=%s", cfg.RPCURL, cfg.ContractAddress)

	bc, err := blockchain.NewClient(cfg)
	if err != nil {
		log.Fatal("Blockchain connection failed: %v", err)
	}
	defer bc.Close()
	
	log.Info("Blockchain client connected successfully")

	router := internal.NewRouter(bc)

	addr := ":" + cfg.Port
	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info("Starting Service-Exchange API on port: %v", cfg.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("Server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Info("Shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("Shutdown error: %v", err)
	} else {
		log.Info("Server stopped")
	}
}

