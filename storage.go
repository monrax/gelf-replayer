package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Storage struct {
	dataDir     string
	maxFileSize int64
	currentFile string
	fileCounter int
}

func NewStorage() *Storage {
	dataDir := "logs"
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		panic(fmt.Sprintf("Failed to create data directory: %v", err))
	}
	return &Storage{
		dataDir:     dataDir,
		maxFileSize: 1024 * 1024, // 1 MiB default
		fileCounter: 0,
	}
}

func (s *Storage) Store(msg *GELFMessage) error {
	// Create directory structure based on current date
	dateDir := filepath.Join(s.dataDir, time.Now().Format("2006-01-02"))
	if err := os.MkdirAll(dateDir, 0755); err != nil {
		return fmt.Errorf("failed to create date directory: %v", err)
	}

	// Marshal the message to JSON first to get its size
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %v", err)
	}

	// Check if we need to rotate to a new file
	messageSize := int64(len(data) + 1) // +1 for the newline character
	if s.currentFile == "" || s.shouldRotateFile(messageSize) {
		if err := s.rotateFile(dateDir); err != nil {
			return fmt.Errorf("failed to rotate file: %v", err)
		}
	}

	// Append the JSON line to the current file
	file, err := os.OpenFile(s.currentFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file for writing: %v", err)
	}
	defer file.Close()

	// Write the JSON line with a newline
	if _, err := file.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("failed to write to file: %v", err)
	}

	return nil
}

func (s *Storage) shouldRotateFile(messageSize int64) bool {
	// Check if current file exists and its size
	if s.currentFile == "" {
		return true
	}

	info, err := os.Stat(s.currentFile)
	if err != nil {
		// File doesn't exist or can't be stat'd, need to rotate
		return true
	}

	// Rotate if adding this message would exceed the limit
	return info.Size()+messageSize >= s.maxFileSize
}

func (s *Storage) rotateFile(dateDir string) error {
	// Find the next available file number
	for {
		filename := filepath.Join(dateDir, fmt.Sprintf("gelf_%d.ndjson", s.fileCounter))
		if _, err := os.Stat(filename); os.IsNotExist(err) {
			s.currentFile = filename
			break
		}
		s.fileCounter++
	}

	// Create the new file
	file, err := os.Create(s.currentFile)
	if err != nil {
		return fmt.Errorf("failed to create new file: %v", err)
	}
	file.Close()

	return nil
}

func (s *Storage) GetAll() ([]*GELFMessage, error) {
	var allLogs []*GELFMessage

	// Walk through all date directories
	err := filepath.Walk(s.dataDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip if it's a directory or not an NDJSON file
		if info.IsDir() || filepath.Ext(path) != ".ndjson" {
			return nil
		}

		// Skip if it's not a gelf_*.ndjson file
		base := filepath.Base(path)
		if !strings.HasPrefix(base, "gelf_") {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read %s: %v", path, err)
		}

		// Parse NDJSON format - each line is a separate JSON object
		reader := bytes.NewReader(data)
		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
			line := scanner.Text()
			if line == "" {
				continue
			}

			var msg GELFMessage
			if err := json.Unmarshal([]byte(line), &msg); err != nil {
				return fmt.Errorf("failed to parse line in %s: %v", path, err)
			}

			allLogs = append(allLogs, &msg)
		}
		if err := scanner.Err(); err != nil {
			return fmt.Errorf("failed to scan %s: %v", path, err)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk log directories: %v", err)
	}

	return allLogs, nil
}

func (s *Storage) GetFromDay(day string) ([]*GELFMessage, error) {
	var allLogs []*GELFMessage

	// Construct the day directory path
	dayDir := filepath.Join(s.dataDir, day)

	// Check if the day directory exists
	if _, err := os.Stat(dayDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("day directory %s does not exist", dayDir)
	}

	// Walk through the day directory
	err := filepath.Walk(dayDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip if it's a directory or not an NDJSON file
		if info.IsDir() || filepath.Ext(path) != ".ndjson" {
			return nil
		}

		// Skip if it's not a gelf_*.ndjson file
		base := filepath.Base(path)
		if !strings.HasPrefix(base, "gelf_") {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read %s: %v", path, err)
		}

		// Parse NDJSON format - each line is a separate JSON object
		reader := bytes.NewReader(data)
		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
			line := scanner.Text()
			if line == "" {
				continue
			}

			var msg GELFMessage
			if err := json.Unmarshal([]byte(line), &msg); err != nil {
				return fmt.Errorf("failed to parse line in %s: %v", path, err)
			}

			allLogs = append(allLogs, &msg)
		}
		if err := scanner.Err(); err != nil {
			return fmt.Errorf("failed to scan %s: %v", path, err)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk day directory: %v", err)
	}

	return allLogs, nil
}

func (s *Storage) GetFromFile(filePath string) ([]*GELFMessage, error) {
	var logs []*GELFMessage

	// Check if the file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("file %s does not exist", filePath)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %v", filePath, err)
	}

	// Parse NDJSON format - each line is a separate JSON object
	reader := bytes.NewReader(data)
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var msg GELFMessage
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			return nil, fmt.Errorf("failed to parse line in %s: %v", filePath, err)
		}

		logs = append(logs, &msg)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan %s: %v", filePath, err)
	}

	return logs, nil
}

func (s *Storage) List() error {
	logs, err := s.GetAll()
	if err != nil {
		return err
	}

	if len(logs) == 0 {
		fmt.Println("No stored logs found")
		return nil
	}

	fmt.Printf("Found %d stored GELF messages:\n\n", len(logs))

	// Group by date
	byDate := make(map[string][]*GELFMessage)
	for _, log := range logs {
		date := log.ReceivedAt.Format("2006-01-02")
		byDate[date] = append(byDate[date], log)
	}

	for date, dateLogs := range byDate {
		fmt.Printf("Date: %s (%d messages)\n", date, len(dateLogs))
		for i, log := range dateLogs {
			if i >= 5 { // Show only first 5 per date
				fmt.Printf("  ... and %d more\n", len(dateLogs)-5)
				break
			}
			fmt.Printf("  [%s] %s: %s\n",
				log.ReceivedAt.Format("15:04:05"),
				log.Host,
				log.ShortMessage)
		}
		fmt.Println()
	}

	return nil
}

func (s *Storage) Clear() error {
	// Remove the entire logs directory and recreate it
	if err := os.RemoveAll(s.dataDir); err != nil {
		return fmt.Errorf("failed to remove logs directory: %v", err)
	}

	if err := os.MkdirAll(s.dataDir, 0755); err != nil {
		return fmt.Errorf("failed to recreate logs directory: %v", err)
	}

	return nil
}
