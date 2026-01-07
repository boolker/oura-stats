package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Storage struct {
	baseDir string
}

func New(baseDir string) (*Storage, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("creating storage directory: %w", err)
	}

	return &Storage{
		baseDir: baseDir,
	}, nil
}

func (s *Storage) SaveData(dataType string, data interface{}) error {
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	filename := fmt.Sprintf("%s_%s.json", dataType, timestamp)
	filepath := filepath.Join(s.baseDir, filename)

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling data: %w", err)
	}

	if err := os.WriteFile(filepath, jsonData, 0644); err != nil {
		return fmt.Errorf("writing file: %w", err)
	}

	return nil
}

func (s *Storage) SaveDailyData(dataType string, date string, data interface{}) error {
	dateDir := filepath.Join(s.baseDir, date)
	if err := os.MkdirAll(dateDir, 0755); err != nil {
		return fmt.Errorf("creating date directory: %w", err)
	}

	filename := fmt.Sprintf("%s.json", dataType)
	filepath := filepath.Join(dateDir, filename)

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling data: %w", err)
	}

	if err := os.WriteFile(filepath, jsonData, 0644); err != nil {
		return fmt.Errorf("writing file: %w", err)
	}

	return nil
}

func (s *Storage) GetLatestFile(dataType string) (string, error) {
	files, err := filepath.Glob(filepath.Join(s.baseDir, fmt.Sprintf("%s_*.json", dataType)))
	if err != nil {
		return "", fmt.Errorf("globbing files: %w", err)
	}

	if len(files) == 0 {
		return "", fmt.Errorf("no files found for type: %s", dataType)
	}

	return files[len(files)-1], nil
}
