package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testConfig(t *testing.T) *Config {
	// helper generating a baseline config
	cfg := &Config{
		PublicURL:    "http://localhost:8222",
		DataDir:      t.TempDir(),
		Port:         "0",
		Debug:        false,
		MaxFile:      5 * 1024 * 1024, // 5MB
		MaxTotal:     50 * 1024 * 1024,
		MinPerGig:    30,
		UploadSecret: "pw",
		MaxChunk:     512 * 1024, // 512KB
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("baseline validate: %v", err)
	}
	return cfg
}

func TestConfigValidation(t *testing.T) {
	cfg := testConfig(t)
	cfg.MaxChunk = cfg.MaxFile + 1
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for max-chunk > max-file")
	}
	cfg.MaxChunk = 0
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for zero max-chunk")
	}
}

func TestChunkedUploadPUT(t *testing.T) {
	cfg := testConfig(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/", cfg.routeRoot)
	srv := httptest.NewServer(withSecurityHeaders(auth(cfg, mux.ServeHTTP)))
	defer srv.Close()

	// 1.2MB payload -> expect 3 chunks with 512KB chunk size
	size := 1200 * 1024
	payload := bytes.Repeat([]byte("A"), size)

	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/big.bin", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+cfg.UploadSecret)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("status=%d body=%s", res.StatusCode, b)
	}
	var out struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Size   int64  `json:"size"`
		Chunks int    `json:"chunks"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		// Body should be decodable as JSON; fail test if not
		t.Fatalf("decode json: %v", err)
	}
	if out.Size != int64(size) {
		t.Fatalf("expected size %d got %d", size, out.Size)
	}
	if out.Chunks < 3 {
		t.Fatalf("expected >=3 chunks got %d", out.Chunks)
	}
	// verify chunk files exist
	dir := filepath.Join(cfg.DataDir, out.ID)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	found := 0
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "chunk-") && strings.HasSuffix(e.Name(), ".gz") {
			found++
			// spot check gzip
			f, _ := os.Open(filepath.Join(dir, e.Name()))
			gz, _ := gzip.NewReader(f)
			buf := make([]byte, 8)
			gz.Read(buf)
			gz.Close()
			f.Close()
		}
	}
	if found != out.Chunks {
		t.Fatalf("metadata chunks %d != files %d", out.Chunks, found)
	}
}

func TestRejectTooLargeAfterStreaming(t *testing.T) {
	cfg := testConfig(t)
	cfg.MaxFile = 600 * 1024  // 600KB
	cfg.MaxChunk = 512 * 1024 // first chunk ok, overall size triggers reject
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", cfg.routeRoot)
	srv := httptest.NewServer(withSecurityHeaders(auth(cfg, mux.ServeHTTP)))
	defer srv.Close()

	payload := bytes.Repeat([]byte("B"), 800*1024) // 800KB > 600KB limit
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/toolarge.bin", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+cfg.UploadSecret)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusRequestEntityTooLarge {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("expected 413 got %d body=%s", res.StatusCode, b)
	}
}

func TestFormUpload(t *testing.T) {
	cfg := testConfig(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/upload", auth(cfg, cfg.handleUploadForm))
	srv := httptest.NewServer(withSecurityHeaders(mux))
	defer srv.Close()

	body := &bytes.Buffer{}
	contentType := newMultipart(body, "file", "doc.txt", bytes.NewReader([]byte("hello world")))
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/upload", body)
	req.Header.Set("Authorization", "Bearer "+cfg.UploadSecret)
	req.Header.Set("Content-Type", contentType)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("expected 201 got %d body=%s", res.StatusCode, b)
	}
}

// minimal handcrafted multipart builder
func newMultipart(dst *bytes.Buffer, field, filename string, r io.Reader) string {
	boundary := "TESTBOUNDARY"
	dst.WriteString("--" + boundary + "\r\n")
	dst.WriteString("Content-Disposition: form-data; name=\"" + field + "\"; filename=\"" + filename + "\"\r\n")
	dst.WriteString("Content-Type: application/octet-stream\r\n\r\n")
	io.Copy(dst, r)
	dst.WriteString("\r\n--" + boundary + "--\r\n")
	return "multipart/form-data; boundary=" + boundary
}

func TestReassembleUploadedFile(t *testing.T) {
	cfg := testConfig(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/", cfg.routeRoot)
	srv := httptest.NewServer(withSecurityHeaders(auth(cfg, mux.ServeHTTP)))
	defer srv.Close()

	size := 700 * 1024 // > one chunk but < two full chunks
	payload := bytes.Repeat([]byte("Z"), size)
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/sample.bin", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+cfg.UploadSecret)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("status %d body %s", res.StatusCode, b)
	}
	var out struct {
		ID     string `json:"id"`
		Size   int64  `json:"size"`
		Chunks int    `json:"chunks"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Size != int64(size) {
		t.Fatalf("size mismatch got %d want %d", out.Size, size)
	}

	// reassemble
	var buf bytes.Buffer
	if err := reassembleFile(filepath.Join(cfg.DataDir, out.ID), &buf); err != nil {
		t.Fatalf("reassemble: %v", err)
	}
	if buf.Len() != size {
		t.Fatalf("reassembled size %d != %d", buf.Len(), size)
	}
	for i := 0; i < 16; i++ {
		if buf.Bytes()[i] != 'Z' {
			t.Fatal("unexpected content in reassembled output")
		}
	}
}

func TestExactChunkBoundaries(t *testing.T) {
	cfg := testConfig(t)
	// ensure file limit bigger than 2 chunks
	cfg.MaxFile = cfg.MaxChunk * 4
	mux := http.NewServeMux()
	mux.HandleFunc("/", cfg.routeRoot)
	srv := httptest.NewServer(withSecurityHeaders(auth(cfg, mux.ServeHTTP)))
	defer srv.Close()

	size := int(cfg.MaxChunk * 2) // exactly two chunks
	payload := bytes.Repeat([]byte("C"), size)
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/two.bin", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+cfg.UploadSecret)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("status %d body %s", res.StatusCode, b)
	}
	var out struct {
		ID     string `json:"id"`
		Chunks int    `json:"chunks"`
		Size   int64  `json:"size"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Chunks != 2 {
		t.Fatalf("expected 2 chunks got %d", out.Chunks)
	}
	if out.Size != int64(size) {
		t.Fatalf("size mismatch got %d want %d", out.Size, size)
	}
}
