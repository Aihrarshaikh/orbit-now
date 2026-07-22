package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"deploy-platform/api/internal/config"
	"deploy-platform/api/internal/database"
	"deploy-platform/api/internal/deploy"
	"deploy-platform/api/internal/gateway"
	"deploy-platform/api/internal/httpapi"
	"deploy-platform/api/internal/pulse"
)

func main() {
	cfg := config.Load()
	dataDir := filepath.Dir(cfg.DatabasePath)

	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("migrate database: %v", err)
	}

	gw := gateway.NewManager()
	deployer := deploy.NewService(db, dataDir, gw)
	deployer.RestoreGateways()

	if cfg.AdminGateway {
		go startAdminGateway(gw, dataDir, cfg.ControlPort)
	} else {
		log.Printf("Gateway: Admin Quick Tunnel off (Mission Control → custom domain plan). Set ADMIN_GATEWAY=1 to enable temporarily.")
	}

	runCtx, runCancel := context.WithCancel(context.Background())
	defer runCancel()
	go pulse.New(db, deployer, cfg.PulseIntervalSec).Start(runCtx)

	server := &http.Server{
		Addr:              cfg.Address(),
		Handler:           httpapi.NewRouter(db, deployer, gw, dataDir, cfg.ControlPort),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("Mission Core listening on http://%s", cfg.Address())
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve API: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	runCancel()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	gw.StopAll()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("shutdown API: %v", err)
	}
}

func startAdminGateway(gw *gateway.Manager, dataDir string, controlPort int) {
	log.Printf("Gateway: opening Mission Control tunnel on port %d…", controlPort)
	url, err := gw.StartAdmin(controlPort)
	if err != nil {
		log.Printf("Gateway: admin tunnel failed: %v", err)
		return
	}
	if err := gateway.PersistURL(dataDir, url); err != nil {
		log.Printf("Gateway: persist admin URL: %v", err)
	}
	log.Printf("Gateway: Mission Control public URL → %s", url)
}
