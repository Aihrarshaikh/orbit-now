package gateway

import (
	"os"
	"path/filepath"
	"strings"
)

// PersistURL writes the admin Gateway URL to disk so it survives UI refreshes
// and can be read after a reboot (URL itself still changes on Quick Tunnel restart).
func PersistURL(dataDir, url string) error {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dataDir, "admin-gateway.url")
	return os.WriteFile(path, []byte(strings.TrimSpace(url)+"\n"), 0o644)
}

func ReadPersistedURL(dataDir string) string {
	raw, err := os.ReadFile(filepath.Join(dataDir, "admin-gateway.url"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}
