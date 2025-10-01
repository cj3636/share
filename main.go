package main

import (
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	defaultMaxFileBytes  = int64(100 * 1024 * 1024)       // 100MB per file default
	defaultMaxTotalBytes = int64(10 * 1024 * 1024 * 1024) // 10GB total (placeholder for future logic)
	defaultMaxChunkBytes = int64(100 * 1024 * 1024)       // 100MB chunk default
)

type Config struct {
	PublicURL    string
	DataDir      string
	Port         string
	Debug        bool
	MaxFile      int64
	MaxTotal     int64
	MinPerGig    float64
	UploadSecret string
	MaxChunk     int64
}

func getenvDefault(name, def string) string {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return def
	}
	return v
}

func getenvInt64(name string, def int64) int64 {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func getenvFloat(name string, def float64) float64 {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return def
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func getenvBool(name string, def bool) bool {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return def
	}
	switch strings.ToLower(v) {
	case "1", "true", "yes", "y":
		return true
	case "0", "false", "no", "n":
		return false
	default:
		return def
	}
}

func loadConfig() (*Config, error) {
	cfg := &Config{}
	public := flag.String("public", getenvDefault("PUBLIC_URL", "http://localhost:8222"), "Public URL")
	dataDir := flag.String("data", getenvDefault("DATA_DIR", "data"), "Data directory")
	port := flag.String("port", getenvDefault("PORT", "8222"), "Port")
	debug := flag.Bool("debug", getenvBool("DEBUG", true), "Debug logging")
	maxFile := flag.Int64("max-file", getenvInt64("MAX_FILE", defaultMaxFileBytes), "Max bytes per file")
	maxTotal := flag.Int64("max-total", getenvInt64("MAX_TOTAL", defaultMaxTotalBytes), "Max total bytes (not strictly enforced yet)")
	minPerGig := flag.Float64("min-per-gig", getenvFloat("MIN_PER_GIG", 30), "Minutes per gigabyte lifetime (future use)")
	uploadSecret := flag.String("upload-secret", getenvDefault("UPLOAD_SECRET", "password"), "Bearer token for uploads")
	maxChunk := flag.Int64("max-chunk", getenvInt64("MAX_CHUNK", defaultMaxChunkBytes), "Max bytes per chunk (must be <= max-file)")
	flag.Parse()

	cfg.PublicURL = *public
	cfg.DataDir = *dataDir
	cfg.Port = *port
	cfg.Debug = *debug
	cfg.MaxFile = *maxFile
	cfg.MaxTotal = *maxTotal
	cfg.MinPerGig = *minPerGig
	cfg.UploadSecret = *uploadSecret
	cfg.MaxChunk = *maxChunk
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	if c.MaxFile <= 0 {
		return errors.New("max-file must be > 0")
	}
	if c.MaxChunk <= 0 {
		return errors.New("max-chunk must be > 0")
	}
	if c.MaxChunk > c.MaxFile {
		return fmt.Errorf("max-chunk (%d) cannot exceed max-file (%d)", c.MaxChunk, c.MaxFile)
	}
	if c.MaxTotal < c.MaxFile {
		return errors.New("max-total must be >= max-file")
	}
	return nil
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "create data dir: %v\n", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/upload", auth(cfg, cfg.handleUploadForm))
	mux.HandleFunc("/", cfg.routeRoot)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           withSecurityHeaders(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}
	if cfg.Debug {
		fmt.Printf("listening on :%s\n", cfg.Port)
	}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
	}
}

func (c *Config) routeRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPut {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			http.Error(w, "missing filename", http.StatusBadRequest)
			return
		}
		if err := c.saveIncomingStream(w, r, name); err != nil {
			if c.Debug {
				fmt.Println("upload error:", err)
			}
		}
		return
	}
	if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/f/") {
		// /f/{id}/{name}
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/f/"), "/")
		if len(parts) < 2 {
			http.Error(w, "bad path", http.StatusBadRequest)
			return
		}
		id := parts[0]
		name := strings.Join(parts[1:], "/")
		if err := c.handleDownload(w, r, id, name); err != nil {
			if c.Debug {
				fmt.Println("download error:", err)
			}
		}
		return
	}
	http.NotFound(w, r)
}

func auth(cfg *Config, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.UploadSecret != "" {
			authz := r.Header.Get("Authorization")
			if !strings.HasPrefix(authz, "Bearer ") || strings.TrimPrefix(authz, "Bearer ") != cfg.UploadSecret {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		h(w, r)
	}
}

func (c *Config) handleUploadForm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file required", http.StatusBadRequest)
		return
	}
	defer file.Close()
	if err := c.saveReader(w, header.Filename, file); err != nil {
		if c.Debug {
			fmt.Println("form upload error:", err)
		}
		return
	}
}

func (c *Config) saveIncomingStream(w http.ResponseWriter, r *http.Request, filename string) error {
	if r.ContentLength > 0 && r.ContentLength > c.MaxFile {
		http.Error(w, "file too large", http.StatusRequestEntityTooLarge)
		return fmt.Errorf("too large upfront")
	}
	return c.saveReader(w, filename, r.Body)
}

func sanitizeName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	if name == "." || name == "" {
		return "file"
	}
	return name
}

func (c *Config) saveReader(w http.ResponseWriter, origName string, r io.Reader) error {
	name := sanitizeName(origName)

	idSrc := fmt.Sprintf("%s-%d", name, time.Now().UnixNano())
	sum := sha256.Sum256([]byte(idSrc))
	id := hex.EncodeToString(sum[:8])

	dir := filepath.Join(c.DataDir, id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return err
	}
	var (
		buf        = make([]byte, c.MaxChunk)
		total      int64
		chunkIndex int
		hasher     = sha256.New()
	)
	for {
		n, readErr := io.ReadFull(r, buf)
		if readErr == io.ErrUnexpectedEOF || readErr == io.EOF {
			if n == 0 && total == 0 {
				http.Error(w, "empty file", http.StatusBadRequest)
				return errors.New("empty")
			}
			if n > 0 {
				if err := c.writeChunk(dir, chunkIndex, buf[:n]); err != nil {
					http.Error(w, "server error", http.StatusInternalServerError)
					return err
				}
				total += int64(n)
				chunkIndex++
				hasher.Write(buf[:n])
			}
			break
		}
		if readErr != nil && readErr != io.ErrUnexpectedEOF {
			http.Error(w, "read error", http.StatusBadRequest)
			return readErr
		}
		if err := c.writeChunk(dir, chunkIndex, buf[:n]); err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return err
		}
		total += int64(n)
		chunkIndex++
		hasher.Write(buf[:n])
		if total > c.MaxFile {
			http.Error(w, "file too large", http.StatusRequestEntityTooLarge)
			return fmt.Errorf("exceeded max-file after chunk boundary")
		}
	}
	checksum := hex.EncodeToString(hasher.Sum(nil))
	meta := fmt.Sprintf("%s\n%d\n%d\n%s\n%s\n", name, total, chunkIndex, time.Now().UTC().Format(time.RFC3339), checksum)
	if err := os.WriteFile(filepath.Join(dir, "meta"), []byte(meta), 0o644); err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return err
	}
	// prune if needed
	if err := c.pruneIfNeeded(); err != nil && c.Debug {
		fmt.Println("prune error:", err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_, _ = fmt.Fprintf(w, `{"id":"%s","name":"%s","size":%d,"chunks":%d,"sha256":"%s"}`, id, name, total, chunkIndex, checksum)
	return nil
}

func (c *Config) writeChunk(dir string, idx int, data []byte) error {
	chunkPath := filepath.Join(dir, fmt.Sprintf("chunk-%05d.gz", idx))
	f, err := os.Create(chunkPath)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	gw, err := gzip.NewWriterLevel(f, gzip.BestSpeed)
	if err != nil {
		return err
	}
	if _, err := gw.Write(data); err != nil {
		_ = gw.Close()
		return err
	}
	return gw.Close()
}

func (c *Config) handleDownload(w http.ResponseWriter, r *http.Request, id, name string) error {
	dir := filepath.Join(c.DataDir, id)
	metaPath := filepath.Join(dir, "meta")
	b, err := os.ReadFile(metaPath)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return err
	}
	scanner := bufio.NewScanner(strings.NewReader(string(b)))
	var metaLines []string
	for scanner.Scan() {
		metaLines = append(metaLines, scanner.Text())
	}
	if len(metaLines) < 5 {
		http.Error(w, "corrupt meta", http.StatusInternalServerError)
		return fmt.Errorf("meta malformed")
	}
	storedName := metaLines[0]
	totalSize, _ := strconv.ParseInt(metaLines[1], 10, 64)
	checksum := metaLines[4]
	if name != storedName {
		http.Error(w, "name mismatch", http.StatusBadRequest)
		return fmt.Errorf("name mismatch")
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", storedName))
	w.Header().Set("X-Checksum-SHA256", checksum)
	w.Header().Set("Content-Length", strconv.FormatInt(totalSize, 10))
	return reassembleFile(dir, w)
}

func (c *Config) pruneIfNeeded() error {
	if c.MaxTotal <= 0 {
		return nil
	}
	var total int64
	type entry struct {
		id   string
		mod  time.Time
		size int64
	}
	var entries []entry
	dirs, err := os.ReadDir(c.DataDir)
	if err != nil {
		return err
	}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		id := d.Name()
		dirPath := filepath.Join(c.DataDir, id)
		var dirSize int64
		filepath.Walk(dirPath, func(p string, info os.FileInfo, err error) error {
			if err == nil && !info.IsDir() {
				dirSize += info.Size()
			}
			return nil
		})
		total += dirSize
		fi, err := os.Stat(filepath.Join(dirPath, "meta"))
		mod := time.Now()
		if err == nil {
			mod = fi.ModTime()
		}
		entries = append(entries, entry{id, mod, dirSize})
	}
	if total <= c.MaxTotal {
		return nil
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].mod.Before(entries[j].mod) })
	for _, e := range entries {
		if total <= c.MaxTotal {
			break
		}
		os.RemoveAll(filepath.Join(c.DataDir, e.id))
		total -= e.size
	}
	return nil
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}
