// upupa_backend/internal/features/logs/file_logger.go
package logs

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultLogDir        = "/var/log/upupa"
	defaultMaxSizeBytes  = 50 * 1024 * 1024 // 50 MB
	defaultRetentionDays = 30
)

type FileLogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Method    string `json:"method"`
	URL       string `json:"url"`
	Status    int    `json:"status"`
	IP        string `json:"ip"`
	Referer   string `json:"referer"`
}

type FileLogger struct {
	mu            sync.Mutex
	dir           string
	archiveDir    string
	activeFile    *os.File
	activePath    string
	currentDate   string
	currentSize   int64
	maxSizeBytes  int64
	retentionDays int
}

func NewFileLoggerFromEnv() (*FileLogger, error) {
	logDir := strings.TrimSpace(os.Getenv("UPUPA_LOG_DIR"))
	if logDir == "" {
		logDir = defaultLogDir
	}

	maxSize := int64(defaultMaxSizeBytes)
	if v := strings.TrimSpace(os.Getenv("UPUPA_LOG_MAX_MB")); v != "" {
		if mb, err := strconv.ParseInt(v, 10, 64); err == nil && mb > 0 {
			maxSize = mb * 1024 * 1024
		}
	}

	retention := defaultRetentionDays
	if v := strings.TrimSpace(os.Getenv("UPUPA_LOG_RETENTION_DAYS")); v != "" {
		if days, err := strconv.Atoi(v); err == nil && days > 0 {
			retention = days
		}
	}

	return NewFileLogger(logDir, maxSize, retention)
}

func NewFileLogger(logDir string, maxSizeBytes int64, retentionDays int) (*FileLogger, error) {
	if maxSizeBytes <= 0 {
		maxSizeBytes = defaultMaxSizeBytes
	}
	if retentionDays <= 0 {
		retentionDays = defaultRetentionDays
	}

	archiveDir := filepath.Join(logDir, "archive")
	if err := os.MkdirAll(archiveDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directories: %w", err)
	}

	fl := &FileLogger{
		dir:           logDir,
		archiveDir:    archiveDir,
		maxSizeBytes:  maxSizeBytes,
		retentionDays: retentionDays,
	}

	if err := fl.openActiveFile(time.Now()); err != nil {
		return nil, err
	}

	fl.cleanupOldArchives(time.Now())
	return fl, nil
}

func (fl *FileLogger) openActiveFile(now time.Time) error {
	dateStr := now.Format("2006-01-02")
	activePath := filepath.Join(fl.dir, "access.log")

	if fl.activeFile != nil {
		_ = fl.activeFile.Close()
		fl.activeFile = nil
	}

	f, err := os.OpenFile(activePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file %s: %w", activePath, err)
	}

	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return fmt.Errorf("failed to stat log file %s: %w", activePath, err)
	}

	fl.activeFile = f
	fl.activePath = activePath
	fl.currentDate = dateStr
	fl.currentSize = info.Size()
	return nil
}

func (fl *FileLogger) rotateAndArchive(now time.Time) error {
	if fl.activeFile != nil {
		_ = fl.activeFile.Sync()
		_ = fl.activeFile.Close()
		fl.activeFile = nil
	}

	if info, err := os.Stat(fl.activePath); err == nil && info.Size() > 0 {
		stamp := now.Format("20060102-150405")
		gzName := fmt.Sprintf("access-%s.log.gz", stamp)
		gzPath := filepath.Join(fl.archiveDir, gzName)

		if err := compressFileToGzip(fl.activePath, gzPath); err == nil {
			_ = os.Remove(fl.activePath)
		}
	}

	fl.cleanupOldArchives(now)
	return fl.openActiveFile(now)
}

func compressFileToGzip(srcPath, dstPath string) error {
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	gw := gzip.NewWriter(dst)
	if _, err := io.Copy(gw, src); err != nil {
		_ = gw.Close()
		return err
	}
	return gw.Close()
}

func (fl *FileLogger) cleanupOldArchives(now time.Time) {
	cutoff := now.AddDate(0, 0, -fl.retentionDays)
	entries, err := os.ReadDir(fl.archiveDir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(fl.archiveDir, entry.Name()))
		}
	}
}

func (fl *FileLogger) WriteRequestLog(method, reqURL string, status int, ip, referer string, createdAt time.Time) error {
	level := "info"
	if status >= 500 {
		level = "error"
	} else if status >= 400 {
		level = "warn"
	}

	entry := FileLogEntry{
		Timestamp: createdAt.UTC().Format(time.RFC3339Nano),
		Level:     level,
		Method:    method,
		URL:       reqURL,
		Status:    status,
		IP:        ip,
		Referer:   referer,
	}

	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	line = append(line, '\n')

	fl.mu.Lock()
	defer fl.mu.Unlock()

	dateStr := createdAt.Format("2006-01-02")
	if dateStr != fl.currentDate || fl.currentSize+int64(len(line)) > fl.maxSizeBytes {
		if err := fl.rotateAndArchive(createdAt); err != nil {
			return err
		}
	}

	if fl.activeFile == nil {
		if err := fl.openActiveFile(createdAt); err != nil {
			return err
		}
	}

	n, err := fl.activeFile.Write(line)
	if err != nil {
		return err
	}
	fl.currentSize += int64(n)
	return nil
}

func (fl *FileLogger) Close() error {
	fl.mu.Lock()
	defer fl.mu.Unlock()

	if fl.activeFile == nil {
		return nil
	}
	err := fl.activeFile.Close()
	fl.activeFile = nil
	return err
}
