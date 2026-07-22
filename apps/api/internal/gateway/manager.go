package gateway

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os/exec"
	"regexp"
	"sync"
	"time"
)

var (
	urlPattern = regexp.MustCompile(`https://[a-zA-Z0-9-]+\.trycloudflare\.com`)
	ErrTimeout = errors.New("timed out waiting for Cloudflare tunnel URL")
)

// AdminID is the reserved tunnel key for Mission Control itself.
const AdminID = "mission-control"

type Manager struct {
	mu      sync.Mutex
	tunnels map[string]*tunnel
}

type tunnel struct {
	cmd    *exec.Cmd
	cancel context.CancelFunc
	url    string
}

func NewManager() *Manager {
	return &Manager{tunnels: make(map[string]*tunnel)}
}

// Start launches a Quick Tunnel to localPort and waits for the public URL.
// Any existing tunnel for appID is stopped first.
func (m *Manager) Start(appID string, localPort int) (string, error) {
	m.Stop(appID)

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "cloudflared", "tunnel", "--url", fmt.Sprintf("http://127.0.0.1:%d", localPort))
	hideWindow(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return "", err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return "", err
	}

	if err := cmd.Start(); err != nil {
		cancel()
		return "", fmt.Errorf("start cloudflared: %w", err)
	}

	urlCh := make(chan string, 1)
	go scanForURL(stdout, urlCh)
	go scanForURL(stderr, urlCh)

	select {
	case url := <-urlCh:
		m.mu.Lock()
		m.tunnels[appID] = &tunnel{cmd: cmd, cancel: cancel, url: url}
		m.mu.Unlock()

		go m.watch(appID, cmd)
		log.Printf("gateway: %s -> %s", appID, url)
		return url, nil

	case <-time.After(60 * time.Second):
		cancel()
		_ = cmd.Wait()
		return "", ErrTimeout
	}
}

func (m *Manager) Stop(appID string) {
	m.mu.Lock()
	t, ok := m.tunnels[appID]
	if ok {
		delete(m.tunnels, appID)
	}
	m.mu.Unlock()

	if !ok {
		return
	}
	t.cancel()
	if t.cmd.Process != nil {
		_ = t.cmd.Process.Kill()
	}
	_ = t.cmd.Wait()
	log.Printf("gateway: stopped %s", appID)
}

func (m *Manager) URL(appID string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.tunnels[appID]; ok {
		return t.url
	}
	return ""
}

func (m *Manager) AdminURL() string {
	return m.URL(AdminID)
}

// StartAdmin opens a Quick Tunnel to Mission Control (Next.js).
func (m *Manager) StartAdmin(controlPort int) (string, error) {
	return m.Start(AdminID, controlPort)
}

func (m *Manager) StopAdmin() {
	m.Stop(AdminID)
}

func (m *Manager) StopAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.tunnels))
	for id := range m.tunnels {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	for _, id := range ids {
		m.Stop(id)
	}
}

func (m *Manager) watch(appID string, cmd *exec.Cmd) {
	err := cmd.Wait()
	m.mu.Lock()
	t, ok := m.tunnels[appID]
	if ok && t.cmd == cmd {
		delete(m.tunnels, appID)
	}
	m.mu.Unlock()
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Printf("gateway: tunnel for %s exited: %v", appID, err)
	}
}

func scanForURL(r io.Reader, out chan<- string) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		if match := urlPattern.FindString(scanner.Text()); match != "" {
			select {
			case out <- match:
			default:
			}
			return
		}
	}
}

// ExtractURL is exported for tests.
func ExtractURL(line string) string {
	return urlPattern.FindString(line)
}
