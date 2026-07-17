package deploy

import (
	"fmt"
	"os"
	"path/filepath"
)

// EnsureDockerfile writes a generated Dockerfile for detected frameworks.
// Projects that ship their own Dockerfile are left untouched.
func EnsureDockerfile(dir string, fw Framework) error {
	if fw.Name == "dockerfile" {
		return nil
	}

	content, err := dockerfileFor(dir, fw)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte(content), 0o644)
}

func dockerfileFor(dir string, fw Framework) (string, error) {
	switch fw.Name {
	case "static":
		return `FROM nginx:alpine
COPY . /usr/share/nginx/html
EXPOSE 80
`, nil

	case "vite":
		return `FROM node:20-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build
FROM nginx:alpine
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
`, nil

	case "nextjs":
		return `FROM node:20-alpine
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build
ENV PORT=3000 HOSTNAME=0.0.0.0
EXPOSE 3000
CMD ["npm", "start"]
`, nil

	case "express", "node":
		return `FROM node:20-alpine
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
ENV PORT=3000 HOST=0.0.0.0
EXPOSE 3000
CMD ["npm", "start"]
`, nil

	case "go":
		return `FROM golang:alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /bin/app .
FROM alpine
COPY --from=build /bin/app /bin/app
ENV PORT=8080
EXPOSE 8080
CMD ["/bin/app"]
`, nil

	case "python":
		entry := "main.py"
		if !fileExists(dir, entry) && fileExists(dir, "app.py") {
			entry = "app.py"
		}
		return fmt.Sprintf(`FROM python:3.12-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
ENV PORT=8000
EXPOSE 8000
CMD ["python", "%s"]
`, entry), nil

	default:
		return "", fmt.Errorf("no Dockerfile template for framework %q", fw.Name)
	}
}
