// upupa_backend/internal/features/storage/provider.go
package storage

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Provider interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	Get(ctx context.Context, key string) ([]byte, string, error)
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
}

type Config struct {
	Driver       string
	LocalDir     string
	Endpoint     string
	Region       string
	Bucket       string
	AccessKey    string
	SecretKey    string
	UsePathStyle bool
	HTTPClient   *http.Client
}

func LoadConfigFromEnv() Config {
	driver := strings.ToLower(strings.TrimSpace(os.Getenv("UPUPA_STORAGE_DRIVER")))
	if driver == "" {
		driver = "local"
	}

	localDir := strings.TrimSpace(os.Getenv("UPUPA_STORAGE_LOCAL_DIR"))
	if localDir == "" {
		localDir = uploadDir
	}

	usePathStyle := strings.ToLower(strings.TrimSpace(os.Getenv("UPUPA_S3_USE_PATH_STYLE"))) != "false"

	return Config{
		Driver:       driver,
		LocalDir:     localDir,
		Endpoint:     strings.TrimRight(strings.TrimSpace(os.Getenv("UPUPA_S3_ENDPOINT")), "/"),
		Region:       strings.TrimSpace(os.Getenv("UPUPA_S3_REGION")),
		Bucket:       strings.TrimSpace(os.Getenv("UPUPA_S3_BUCKET")),
		AccessKey:    strings.TrimSpace(os.Getenv("UPUPA_S3_ACCESS_KEY")),
		SecretKey:    strings.TrimSpace(os.Getenv("UPUPA_S3_SECRET_KEY")),
		UsePathStyle: usePathStyle,
		HTTPClient:   &http.Client{Timeout: 30 * time.Second},
	}
}

func NewProviderFromEnv() (Provider, error) {
	cfg := LoadConfigFromEnv()
	switch cfg.Driver {
	case "local":
		return NewLocalProvider(cfg.LocalDir), nil
	case "s3":
		return NewS3Provider(cfg)
	default:
		return nil, fmt.Errorf("unsupported storage driver: %s", cfg.Driver)
	}
}

type LocalProvider struct {
	baseDir string
}

func NewLocalProvider(baseDir string) *LocalProvider {
	if baseDir == "" {
		baseDir = uploadDir
	}
	return &LocalProvider{baseDir: baseDir}
}

func (p *LocalProvider) fullPath(key string) (string, error) {
	clean := filepath.Clean(strings.TrimLeft(key, "/"))
	if clean == "." || strings.Contains(clean, "..") {
		return "", fmt.Errorf("invalid storage key")
	}
	return filepath.Join(p.baseDir, clean), nil
}

func (p *LocalProvider) Put(_ context.Context, key string, data []byte, _ string) error {
	target, err := p.fullPath(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o644)
}

func (p *LocalProvider) Get(_ context.Context, key string) ([]byte, string, error) {
	target, err := p.fullPath(key)
	if err != nil {
		return nil, "", err
	}
	data, err := os.ReadFile(target)
	if err != nil {
		return nil, "", err
	}
	contentType := http.DetectContentType(data)
	return data, contentType, nil
}

func (p *LocalProvider) Delete(_ context.Context, key string) error {
	target, err := p.fullPath(key)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (p *LocalProvider) Exists(_ context.Context, key string) (bool, error) {
	target, err := p.fullPath(key)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(target)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

type S3Provider struct {
	cfg    Config
	client *http.Client
}

func NewS3Provider(cfg Config) (*S3Provider, error) {
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("UPUPA_S3_BUCKET is required for s3 driver")
	}
	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}
	if cfg.Endpoint == "" {
		cfg.Endpoint = fmt.Sprintf("https://s3.%s.amazonaws.com", cfg.Region)
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	return &S3Provider{cfg: cfg, client: client}, nil
}

func (s *S3Provider) objectURL(key string) string {
	cleanKey := strings.TrimLeft(key, "/")
	if s.cfg.UsePathStyle {
		return fmt.Sprintf("%s/%s/%s", s.cfg.Endpoint, s.cfg.Bucket, cleanKey)
	}
	schemeAndHost := strings.SplitN(s.cfg.Endpoint, "://", 2)
	if len(schemeAndHost) == 2 {
		return fmt.Sprintf("%s://%s.%s/%s", schemeAndHost[0], s.cfg.Bucket, schemeAndHost[1], cleanKey)
	}
	return fmt.Sprintf("%s/%s/%s", s.cfg.Endpoint, s.cfg.Bucket, cleanKey)
}

func (s *S3Provider) signRequest(req *http.Request, payload []byte) {
	if s.cfg.AccessKey == "" || s.cfg.SecretKey == "" {
		return
	}

	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")

	sum := sha256.Sum256(payload)
	payloadHash := hex.EncodeToString(sum[:])

	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("x-amz-content-sha256", payloadHash)
	if req.Host == "" {
		req.Host = req.URL.Host
	}

	canonicalURI := req.URL.EscapedPath()
	if canonicalURI == "" {
		canonicalURI = "/"
	}

	canonicalHeaders := fmt.Sprintf("host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n", req.Host, payloadHash, amzDate)
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"

	canonicalRequest := strings.Join([]string{
		req.Method,
		canonicalURI,
		req.URL.RawQuery,
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	reqHash := sha256.Sum256([]byte(canonicalRequest))
	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, s.cfg.Region)
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		credentialScope,
		hex.EncodeToString(reqHash[:]),
	}, "\n")

	signingKey := deriveSigningKey(s.cfg.SecretKey, dateStamp, s.cfg.Region, "s3")
	sig := hmacSHA256Hex(signingKey, stringToSign)

	authHeader := fmt.Sprintf(
		"AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		s.cfg.AccessKey,
		credentialScope,
		signedHeaders,
		sig,
	)
	req.Header.Set("Authorization", authHeader)
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

func hmacSHA256Hex(key []byte, data string) string {
	return hex.EncodeToString(hmacSHA256(key, data))
}

func deriveSigningKey(secret, dateStamp, region, service string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+secret), dateStamp)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, service)
	return hmacSHA256(kService, "aws4_request")
}

func (s *S3Provider) Put(ctx context.Context, key string, data []byte, contentType string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, s.objectURL(key), bytes.NewReader(data))
	if err != nil {
		return err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	s.signRequest(req, data)

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("s3 put failed (%d): %s", resp.StatusCode, string(body))
	}
	return nil
}

func (s *S3Provider) Get(ctx context.Context, key string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.objectURL(key), nil)
	if err != nil {
		return nil, "", err
	}
	s.signRequest(req, []byte{})

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, "", os.ErrNotExist
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return nil, "", fmt.Errorf("s3 get failed (%d): %s", resp.StatusCode, string(body))
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = http.DetectContentType(data)
	}
	return data, ct, nil
}

func (s *S3Provider) Delete(ctx context.Context, key string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, s.objectURL(key), nil)
	if err != nil {
		return err
	}
	s.signRequest(req, []byte{})

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("s3 delete failed (%d): %s", resp.StatusCode, string(body))
	}
	return nil
}

func (s *S3Provider) Exists(ctx context.Context, key string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, s.objectURL(key), nil)
	if err != nil {
		return false, err
	}
	s.signRequest(req, []byte{})

	resp, err := s.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return false, nil
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return true, nil
	}
	return false, fmt.Errorf("s3 head failed (%d)", resp.StatusCode)
}
