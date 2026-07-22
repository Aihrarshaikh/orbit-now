package httpapi

import (
	"database/sql"
	"net/http"
	"time"

	"deploy-platform/api/internal/deploy"
	"deploy-platform/api/internal/gateway"
	"github.com/gin-gonic/gin"
)

type handler struct {
	db          *sql.DB
	deployer    *deploy.Service
	gateway     *gateway.Manager
	dataDir     string
	controlPort int
	startedAt   time.Time
}

func NewRouter(db *sql.DB, deployer *deploy.Service, gw *gateway.Manager, dataDir string, controlPort int) http.Handler {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.MaxMultipartMemory = 64 << 20

	h := &handler{
		db:          db,
		deployer:    deployer,
		gateway:     gw,
		dataDir:     dataDir,
		controlPort: controlPort,
		startedAt:   time.Now().UTC(),
	}
	api := router.Group("/api")
	{
		api.GET("/health", h.health)
		api.GET("/gateway/admin", h.adminGateway)
		api.GET("/apps", h.listApps)
		api.POST("/apps", h.createApp)
		api.GET("/apps/:id", h.getApp)
		api.GET("/apps/:id/logs", h.appLogs)
		api.POST("/apps/:id/restart", h.restartApp)
		api.POST("/apps/:id/stop", h.stopApp)
		api.POST("/apps/:id/start", h.startApp)
		api.DELETE("/apps/:id", h.deleteApp)
	}
	return router
}

func (h *handler) health(c *gin.Context) {
	if err := h.db.PingContext(c.Request.Context()); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "unhealthy",
			"error":  "database unavailable",
		})
		return
	}

	adminURL := h.gateway.AdminURL()
	if adminURL == "" {
		adminURL = gateway.ReadPersistedURL(h.dataDir)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":      "healthy",
		"service":     "mission-core",
		"uptimeSec":   int(time.Since(h.startedAt).Seconds()),
		"time":        time.Now().UTC(),
		"adminUrl":    adminURL,
		"controlPort": h.controlPort,
	})
}

func (h *handler) adminGateway(c *gin.Context) {
	adminURL := h.gateway.AdminURL()
	if adminURL == "" {
		adminURL = gateway.ReadPersistedURL(h.dataDir)
	}
	c.JSON(http.StatusOK, gin.H{
		"adminUrl":    adminURL,
		"controlPort": h.controlPort,
		"live":        h.gateway.AdminURL() != "",
	})
}
