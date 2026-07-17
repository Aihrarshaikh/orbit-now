package deploy

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"

	"deploy-platform/api/internal/docker"
)

const (
	portRangeStart = 10000
	portRangeEnd   = 10999
)

type Service struct {
	db      *sql.DB
	dataDir string
}

func NewService(db *sql.DB, dataDir string) *Service {
	return &Service{db: db, dataDir: dataDir}
}

func (s *Service) UploadsDir() string { return filepath.Join(s.dataDir, "uploads") }
func (s *Service) appDir(id string) string {
	return filepath.Join(s.dataDir, "apps", id)
}

func ImageTag(alias string) string      { return "orbit/" + alias }
func ContainerName(alias string) string { return "orbit-" + alias }

// StartDeploy launches the build pipeline in the background.
func (s *Service) StartDeploy(appID, alias, zipPath string) {
	go func() {
		if err := s.deploy(appID, alias, zipPath); err != nil {
			log.Printf("deploy %s (%s) failed: %v", alias, appID, err)
			s.setFailure(appID, err)
			return
		}
		log.Printf("deploy %s (%s) succeeded", alias, appID)
	}()
}

func (s *Service) deploy(appID, alias, zipPath string) error {
	ctx := context.Background()

	s.setStatus(appID, "building")

	dir := s.appDir(appID)
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("clean app directory: %w", err)
	}
	if err := extractZip(zipPath, dir); err != nil {
		return err
	}

	root := projectRoot(dir)
	fw, err := Detect(root)
	if err != nil {
		return err
	}
	s.exec(`UPDATE apps SET framework = ?, updated_at = ? WHERE id = ?`, fw.Name, now(), appID)

	if err := EnsureDockerfile(root, fw); err != nil {
		return err
	}

	tag := ImageTag(alias)
	if err := docker.BuildImage(ctx, root, tag); err != nil {
		return err
	}

	// Replace any container left over from a previous deploy of this alias.
	_ = docker.RemoveContainer(ctx, ContainerName(alias))

	port, err := s.allocatePort(appID)
	if err != nil {
		return err
	}

	containerID, err := docker.RunContainer(ctx, ContainerName(alias), tag, port, fw.ContainerPort)
	if err != nil {
		return err
	}

	s.exec(`
		UPDATE apps
		SET status = 'running', container_id = ?, internal_port = ?, last_error = '', updated_at = ?
		WHERE id = ?`,
		containerID, port, now(), appID,
	)
	return nil
}

// allocatePort returns a host port that no other app claims and that is
// currently free on the machine.
func (s *Service) allocatePort(appID string) (int, error) {
	rows, err := s.db.Query(`SELECT internal_port FROM apps WHERE id != ? AND internal_port > 0`, appID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	used := map[int]bool{}
	for rows.Next() {
		var port int
		if err := rows.Scan(&port); err != nil {
			return 0, err
		}
		used[port] = true
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	for port := portRangeStart; port <= portRangeEnd; port++ {
		if used[port] {
			continue
		}
		listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			continue
		}
		listener.Close()
		return port, nil
	}
	return 0, fmt.Errorf("no free port in range %d-%d", portRangeStart, portRangeEnd)
}

func (s *Service) Remove(ctx context.Context, appID, alias string) {
	_ = docker.RemoveContainer(ctx, ContainerName(alias))
	_ = docker.RemoveImage(ctx, ImageTag(alias))
	_ = os.RemoveAll(s.appDir(appID))
	_ = os.Remove(filepath.Join(s.UploadsDir(), appID+".zip"))
}

func (s *Service) setStatus(appID, status string) {
	s.exec(`UPDATE apps SET status = ?, updated_at = ? WHERE id = ?`, status, now(), appID)
}

func (s *Service) setFailure(appID string, cause error) {
	message := cause.Error()
	if len(message) > 2000 {
		message = message[:2000]
	}
	s.exec(`UPDATE apps SET status = 'failed', last_error = ?, updated_at = ? WHERE id = ?`, message, now(), appID)
}

func (s *Service) exec(query string, args ...any) {
	if _, err := s.db.Exec(query, args...); err != nil {
		log.Printf("update app state: %v", err)
	}
}

func now() string {
	return time.Now().UTC().Format(time.RFC3339)
}
