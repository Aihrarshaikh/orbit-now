package deploy

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// extractZip unpacks archivePath into destDir, guarding against zip-slip.
func extractZip(archivePath, destDir string) error {
	reader, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("open archive: %w", err)
	}
	defer reader.Close()

	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}

	for _, entry := range reader.File {
		cleanName := filepath.Clean(entry.Name)
		if cleanName == "." || strings.HasPrefix(cleanName, "..") || filepath.IsAbs(cleanName) {
			continue
		}

		target := filepath.Join(destDir, cleanName)
		if !strings.HasPrefix(target, filepath.Clean(destDir)+string(os.PathSeparator)) {
			return fmt.Errorf("archive entry escapes destination: %s", entry.Name)
		}

		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := writeZipEntry(entry, target); err != nil {
			return fmt.Errorf("extract %s: %w", entry.Name, err)
		}
	}
	return nil
}

func writeZipEntry(entry *zip.File, target string) error {
	source, err := entry.Open()
	if err != nil {
		return err
	}
	defer source.Close()

	out, err := os.Create(target)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, source)
	return err
}

// projectRoot descends through wrapper folders that ZIP tools often add
// (e.g. my-app.zip containing a single my-app/ directory).
func projectRoot(dir string) string {
	for range 3 {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return dir
		}

		var visible []os.DirEntry
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), ".") && entry.Name() != "__MACOSX" {
				visible = append(visible, entry)
			}
		}

		if len(visible) == 1 && visible[0].IsDir() {
			dir = filepath.Join(dir, visible[0].Name())
			continue
		}
		return dir
	}
	return dir
}
