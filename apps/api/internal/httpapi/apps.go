package httpapi

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"deploy-platform/api/internal/deploy"
	"deploy-platform/api/internal/docker"
	"deploy-platform/api/internal/model"
	"github.com/gin-gonic/gin"
)

var aliasPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,30}[a-z0-9]$`)

const appColumns = `id, name, alias, container_id, internal_port, tunnel_url, status, framework, last_error, created_at, updated_at`

func scanApp(scanner interface{ Scan(...any) error }) (model.App, error) {
	var app model.App
	err := scanner.Scan(
		&app.ID, &app.Name, &app.Alias, &app.ContainerID, &app.InternalPort,
		&app.TunnelURL, &app.Status, &app.Framework, &app.LastError,
		&app.CreatedAt, &app.UpdatedAt,
	)
	return app, err
}

func (h *handler) listApps(c *gin.Context) {
	rows, err := h.db.QueryContext(c.Request.Context(),
		`SELECT `+appColumns+` FROM apps ORDER BY created_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list apps"})
		return
	}
	defer rows.Close()

	apps := make([]model.App, 0)
	for rows.Next() {
		app, err := scanApp(rows)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read app"})
			return
		}
		apps = append(apps, app)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list apps"})
		return
	}

	if stats, err := docker.CollectTelemetry(c.Request.Context()); err == nil {
		for i := range apps {
			name := deploy.ContainerName(apps[i].Alias)
			if tel, ok := stats[name]; ok {
				apps[i].Telemetry = &model.Telemetry{
					CPUPercent:    tel.CPUPercent,
					MemoryUsedMb:  tel.MemoryUsedMb,
					MemoryLimitMb: tel.MemoryLimitMb,
					MemoryPercent: tel.MemoryPercent,
					UptimeSec:     tel.UptimeSec,
				}
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"apps": apps})
}

func (h *handler) createApp(c *gin.Context) {
	name := strings.TrimSpace(c.PostForm("name"))
	alias := strings.TrimSpace(strings.ToLower(c.PostForm("alias")))

	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}
	if !aliasPattern.MatchString(alias) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "alias must be 3-32 characters of lowercase letters, digits, and hyphens"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a ZIP file is required"})
		return
	}
	if !strings.EqualFold(filepath.Ext(file.Filename), ".zip") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only .zip uploads are supported"})
		return
	}

	id, err := newID()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate id"})
		return
	}

	if err := os.MkdirAll(h.deployer.UploadsDir(), 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to prepare upload directory"})
		return
	}
	zipPath := filepath.Join(h.deployer.UploadsDir(), id+".zip")
	if err := c.SaveUploadedFile(file, zipPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save upload"})
		return
	}

	timestamp := time.Now().UTC().Format(time.RFC3339)
	_, err = h.db.ExecContext(c.Request.Context(), `
		INSERT INTO apps (id, name, alias, status, created_at, updated_at)
		VALUES (?, ?, ?, 'queued', ?, ?)`,
		id, name, alias, timestamp, timestamp,
	)
	if err != nil {
		os.Remove(zipPath)
		if strings.Contains(err.Error(), "UNIQUE") {
			c.JSON(http.StatusConflict, gin.H{"error": "alias is already in use"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create app"})
		return
	}

	h.deployer.StartDeploy(id, alias, zipPath)

	app, err := h.fetchApp(c, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load app"})
		return
	}
	c.JSON(http.StatusCreated, app)
}

func (h *handler) getApp(c *gin.Context) {
	app, err := h.fetchApp(c, c.Param("id"))
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "app not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load app"})
		return
	}
	c.JSON(http.StatusOK, app)
}

func (h *handler) appLogs(c *gin.Context) {
	app, err := h.fetchApp(c, c.Param("id"))
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "app not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load app"})
		return
	}
	if app.ContainerID == "" {
		c.JSON(http.StatusOK, gin.H{"logs": app.LastError})
		return
	}

	logs, err := docker.Logs(c.Request.Context(), deploy.ContainerName(app.Alias), 300)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

func (h *handler) restartApp(c *gin.Context) {
	h.containerAction(c, "restart")
}

func (h *handler) stopApp(c *gin.Context) {
	h.containerAction(c, "stop")
}

func (h *handler) startApp(c *gin.Context) {
	h.containerAction(c, "start")
}

func (h *handler) containerAction(c *gin.Context, action string) {
	app, err := h.fetchApp(c, c.Param("id"))
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "app not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load app"})
		return
	}
	if app.ContainerID == "" {
		c.JSON(http.StatusConflict, gin.H{"error": "app has no container yet"})
		return
	}

	var actionErr error
	newStatus := "running"
	switch action {
	case "restart":
		actionErr = h.deployer.RestartApp(c.Request.Context(), app.ID, app.Alias, app.InternalPort)
	case "stop":
		actionErr = h.deployer.StopApp(c.Request.Context(), app.ID, app.Alias)
		newStatus = "stopped"
	case "start":
		actionErr = h.deployer.StartApp(c.Request.Context(), app.ID, app.Alias, app.InternalPort)
	}
	if actionErr != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": actionErr.Error()})
		return
	}

	timestamp := time.Now().UTC().Format(time.RFC3339)
	if _, err := h.db.ExecContext(c.Request.Context(),
		`UPDATE apps SET status = ?, updated_at = ? WHERE id = ?`, newStatus, timestamp, app.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update app"})
		return
	}

	updated, err := h.fetchApp(c, app.ID)
	if err != nil {
		app.Status = newStatus
		c.JSON(http.StatusOK, app)
		return
	}
	c.JSON(http.StatusOK, updated)
}

func (h *handler) deleteApp(c *gin.Context) {
	app, err := h.fetchApp(c, c.Param("id"))
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "app not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load app"})
		return
	}

	h.deployer.Remove(c.Request.Context(), app.ID, app.Alias)

	if _, err := h.db.ExecContext(c.Request.Context(), `DELETE FROM apps WHERE id = ?`, app.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete app"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": app.ID})
}

func (h *handler) fetchApp(c *gin.Context, id string) (model.App, error) {
	row := h.db.QueryRowContext(c.Request.Context(),
		`SELECT `+appColumns+` FROM apps WHERE id = ?`, id)
	return scanApp(row)
}

func newID() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
