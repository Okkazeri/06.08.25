package service

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"06.08.25/archiver/internal/domain"
)

var allowedExtensions = []string{".pdf", ".jpeg", ".jpg"}

func (a *Archive) processTask(ctx context.Context, task domain.Archive) {
	log.Printf("Started processing task %d", task.Id)
	task.Status = "in process"
	if err := a.repo.Update(ctx, task); err != nil {
		log.Printf("Failed to update task status to 'in process': %v", err)
		task.Status = "error"
		_ = a.repo.Update(ctx, task)
		return
	}

	var files []string
	for _, url := range task.URLs {
		filename, err := downloadFile(url)
		if err != nil {
			log.Printf("Failed to download file from %s: %v", url, err)
			continue
		}
		log.Printf("Downloaded file from %s to %s", url, filename)
		files = append(files, filename)
	}

	if len(files) == 0 {
		log.Printf("No valid files downloaded for task %d", task.Id)
		task.Status = "error"
		_ = a.repo.Update(ctx, task)
		return
	}

	tmpDir := "tmp"
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		log.Printf("Failed to create tmp directory: %v", err)
		task.Status = "error"
		_ = a.repo.Update(ctx, task)
		return
	}
	zipPath := filepath.Join(tmpDir, fmt.Sprintf("archive-%d.zip", task.Id))
	err := createZip(zipPath, files)
	if err != nil {
		log.Printf("Failed to create ZIP archive for task %d: %v", task.Id, err)
		task.Status = "error"
		_ = a.repo.Update(ctx, task)
		return
	}

	log.Printf("Successfully created archive %s", zipPath)
	task.Status = "done"
	task.ZipPath = zipPath
	if err := a.repo.Update(ctx, task); err != nil {
		log.Printf("Failed to update task to 'done': %v", err)
		return
	}

	for _, f := range files {
		if err := os.Remove(f); err != nil {
			log.Printf("Failed to remove temp file %s: %v", f, err)
		}
	}
}

func downloadFile(url string) (string, error) {
	log.Printf("Attempting to download from %s", url)
	resp, err := http.Get(url)
	if err != nil {
		log.Printf("HTTP Get error for %s: %v", url, err)
		return "", fmt.Errorf("failed to download %s: %w", url, err)
	}
	defer resp.Body.Close()

	log.Printf("Response status for %s: %s", url, resp.Status)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("non-200 status for %s: %s", url, resp.Status)
	}

	ext := getExtension(url)
	if !isAllowed(ext) {
		log.Printf("Extension %s not allowed for %s", ext, url)
		return "", fmt.Errorf("file extension is not allowed: %s", ext)
	}

	tmpDir := "tmp"
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create tmp directory: %w", err)
	}
	tmpFile, err := os.CreateTemp(tmpDir, "*"+ext)
	if err != nil {
		log.Printf("Failed to create temp file for %s: %v", url, err)
		return "", err
	}
	defer tmpFile.Close()

	_, err = io.Copy(tmpFile, resp.Body)
	if err != nil {
		log.Printf("Failed to copy content for %s: %v", url, err)
		return "", err
	}

	return tmpFile.Name(), nil
}

func getExtension(url string) string {
	return strings.ToLower(filepath.Ext(url))
}

func isAllowed(ext string) bool {
	for _, allowed := range allowedExtensions {
		if ext == allowed {
			return true
		}
	}
	return false
}

func createZip(zipPath string, files []string) error {
	outFile, err := os.Create(zipPath)
	if err != nil {
		return fmt.Errorf("failed to create zip file: %w", err)
	}
	defer outFile.Close()

	zipWriter := zip.NewWriter(outFile)
	defer zipWriter.Close()

	for _, file := range files {
		f, err := os.Open(file)
		if err != nil {
			log.Printf("Failed to open file %s for zipping: %v", file, err)
			continue
		}
		info, err := f.Stat()
		if err != nil {
			log.Printf("Failed to stat file %s: %v", file, err)
			f.Close()
			continue
		}

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			log.Printf("Failed to get zip header for file %s: %v", file, err)
			f.Close()
			continue
		}

		header.Name = filepath.Base(file)
		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			log.Printf("Failed to create zip writer for file %s: %v", file, err)
			f.Close()
			continue
		}

		_, err = io.Copy(writer, f)
		if err != nil {
			log.Printf("Failed to write file %s to zip: %v", file, err)
		}
		f.Close()
	}
	return nil
}
