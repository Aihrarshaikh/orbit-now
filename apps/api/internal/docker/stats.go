package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Telemetry is a live snapshot from `docker stats` + container start time.
type Telemetry struct {
	CPUPercent    float64 `json:"cpuPercent"`
	MemoryUsedMb  float64 `json:"memoryUsedMb"`
	MemoryLimitMb float64 `json:"memoryLimitMb"`
	MemoryPercent float64 `json:"memoryPercent"`
	UptimeSec     int64   `json:"uptimeSec"`
}

type statsRow struct {
	Name     string `json:"Name"`
	CPUPerc  string `json:"CPUPerc"`
	MemUsage string `json:"MemUsage"`
	MemPerc  string `json:"MemPerc"`
}

// CollectTelemetry returns live CPU/memory/uptime keyed by container name.
func CollectTelemetry(ctx context.Context) (map[string]Telemetry, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	raw, err := run(ctx, "stats", "--no-stream", "--format", "{{json .}}")
	if err != nil {
		return nil, err
	}

	out := make(map[string]Telemetry)
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var row statsRow
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			continue
		}
		name := strings.TrimPrefix(row.Name, "/")
		tel := Telemetry{
			CPUPercent:    parsePercent(row.CPUPerc),
			MemoryPercent: parsePercent(row.MemPerc),
		}
		tel.MemoryUsedMb, tel.MemoryLimitMb = parseMemUsage(row.MemUsage)
		out[name] = tel
	}

	// Uptime from inspect StartedAt (one call per container is fine for small fleets).
	for name, tel := range out {
		started, err := containerStartedAt(ctx, name)
		if err == nil && !started.IsZero() {
			tel.UptimeSec = int64(time.Since(started).Seconds())
			if tel.UptimeSec < 0 {
				tel.UptimeSec = 0
			}
			out[name] = tel
		}
	}
	return out, nil
}

func containerStartedAt(ctx context.Context, ref string) (time.Time, error) {
	raw, err := run(ctx, "inspect", "-f", "{{.State.StartedAt}}", ref)
	if err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339Nano, strings.TrimSpace(raw))
}

func parsePercent(s string) float64 {
	s = strings.TrimSpace(strings.TrimSuffix(s, "%"))
	if s == "" || s == "--" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}

func parseMemUsage(s string) (usedMb, limitMb float64) {
	// e.g. "12.3MiB / 7.76GiB"
	parts := strings.Split(s, "/")
	if len(parts) != 2 {
		return 0, 0
	}
	return parseBytesToMb(parts[0]), parseBytesToMb(parts[1])
}

func parseBytesToMb(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "--" {
		return 0
	}
	units := []struct {
		suffix string
		mult   float64
	}{
		{"GiB", 1024},
		{"GB", 1000},
		{"MiB", 1},
		{"MB", 1},
		{"KiB", 1.0 / 1024},
		{"KB", 1.0 / 1000},
		{"B", 1.0 / (1024 * 1024)},
	}
	for _, u := range units {
		if strings.HasSuffix(s, u.suffix) {
			num := strings.TrimSpace(strings.TrimSuffix(s, u.suffix))
			v, err := strconv.ParseFloat(num, 64)
			if err != nil {
				return 0
			}
			return v * u.mult
		}
	}
	return 0
}

// FormatUptime is a small helper for logs/tests.
func FormatUptime(sec int64) string {
	if sec < 60 {
		return fmt.Sprintf("%ds", sec)
	}
	if sec < 3600 {
		return fmt.Sprintf("%dm", sec/60)
	}
	return fmt.Sprintf("%dh %dm", sec/3600, (sec%3600)/60)
}
