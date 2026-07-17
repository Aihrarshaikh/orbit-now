package deploy

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Framework struct {
	Name          string
	ContainerPort int
}

var ErrUnknownFramework = errors.New("could not detect project type: expected a Dockerfile, go.mod, package.json, requirements.txt, or index.html")

func Detect(dir string) (Framework, error) {
	if fileExists(dir, "Dockerfile") {
		return Framework{Name: "dockerfile", ContainerPort: parseExposedPort(filepath.Join(dir, "Dockerfile"))}, nil
	}
	if fileExists(dir, "go.mod") {
		return Framework{Name: "go", ContainerPort: 8080}, nil
	}
	if fileExists(dir, "package.json") {
		return detectNode(dir)
	}
	if fileExists(dir, "requirements.txt") {
		return Framework{Name: "python", ContainerPort: 8000}, nil
	}
	if fileExists(dir, "index.html") {
		return Framework{Name: "static", ContainerPort: 80}, nil
	}
	return Framework{}, ErrUnknownFramework
}

func detectNode(dir string) (Framework, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return Framework{}, err
	}

	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(raw, &pkg); err != nil {
		return Framework{}, errors.New("package.json is not valid JSON")
	}

	hasDep := func(name string) bool {
		_, inDeps := pkg.Dependencies[name]
		_, inDev := pkg.DevDependencies[name]
		return inDeps || inDev
	}

	switch {
	case hasDep("next") || hasConfig(dir, "next.config"):
		return Framework{Name: "nextjs", ContainerPort: 3000}, nil
	case hasDep("vite") || hasConfig(dir, "vite.config"):
		return Framework{Name: "vite", ContainerPort: 80}, nil
	case hasDep("express"):
		return Framework{Name: "express", ContainerPort: 3000}, nil
	default:
		return Framework{Name: "node", ContainerPort: 3000}, nil
	}
}

func hasConfig(dir, prefix string) bool {
	for _, ext := range []string{".js", ".mjs", ".cjs", ".ts", ".mts"} {
		if fileExists(dir, prefix+ext) {
			return true
		}
	}
	return false
}

func fileExists(dir string, name string) bool {
	info, err := os.Stat(filepath.Join(dir, name))
	return err == nil && !info.IsDir()
}

func parseExposedPort(dockerfilePath string) int {
	const fallback = 3000

	file, err := os.Open(dockerfilePath)
	if err != nil {
		return fallback
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(strings.TrimSpace(scanner.Text()))
		if len(fields) >= 2 && strings.EqualFold(fields[0], "EXPOSE") {
			portText := strings.TrimSuffix(fields[1], "/tcp")
			if port, err := strconv.Atoi(portText); err == nil && port > 0 && port < 65536 {
				return port
			}
		}
	}
	return fallback
}
