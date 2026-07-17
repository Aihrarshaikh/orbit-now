package httpapi

import (
	"database/sql"
	"net/http"
	"time"

	"deploy-platform/api/internal/deploy"
	"github.com/gin-gonic/gin"
)

type handler struct {
	db        *sql.DB
	deployer  *deploy.Service
	startedAt time.Time
}

func NewRouter(db *sql.DB, deployer *deploy.Service) http.Handler {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.MaxMultipartMemory = 64 << 20

	h := &handler{db: db, deployer: deployer, startedAt: time.Now().UTC()}
	api := router.Group("/api")
	{
		api.GET("/health", h.health)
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

	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"service":   "deploy-platform-api",
		"uptimeSec": int(time.Since(h.startedAt).Seconds()),
		"time":      time.Now().UTC(),
	})
}
