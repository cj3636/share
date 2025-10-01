# Share

Lightweight chunked file upload microservice in Go. Provides authenticated streaming uploads over PUT or multipart POST. Large files are written to disk in compressed gzip chunks with a configurable maximum chunk size and optional total storage pruning.

## Status
Experimental – intentionally small surface area focusing on reliable streaming storage. Core features: upload, download, integrity (SHA-256), pruning. More advanced UI or listing/index endpoints intentionally omitted.

## Features
- Streaming chunked uploads (PUT /{filename})
- Multipart form uploads (POST /upload; field: `file`)
- Download endpoint with on-the-fly reassembly: `GET /f/{id}/{filename}`
- Per-file SHA-256 checksum (returned in upload JSON, exposed via `X-Checksum-SHA256` header on download)
- Configurable maximum file size (`MAX_FILE`) and chunk size (`MAX_CHUNK`)
- Automatic pruning of oldest files when total size exceeds `MAX_TOTAL`
- Basic auth via bearer token (`UPLOAD_SECRET`)
- Bounded memory usage (only one chunk buffered at a time)
- Minimal security headers (CSP, nosniff, frame denial)

## Quick Start
```bash
# Build & run
go build -o share .
./share -upload-secret mytoken

# PUT upload (stream)
curl -X PUT \
  -H "Authorization: Bearer mytoken" \
  --data-binary @large.bin \
  http://localhost:8222/large.bin

# Multipart upload
curl -X POST \
  -H "Authorization: Bearer mytoken" \
  -F "file=@document.pdf" \
  http://localhost:8222/upload
```
Upload Response (201):
```json
{"id":"ab12cd34","name":"large.bin","size":1234567,"chunks":5,"sha256":"<hex>"}
```
Download:
```bash
curl -L -H "Authorization: Bearer mytoken" \
  -o out.bin http://localhost:8222/f/ab12cd34/large.bin
```
Headers include: `X-Checksum-SHA256: <hex>`

## API Summary
| Method | Path | Description |
|--------|------|-------------|
| PUT | /{filename} | Stream upload raw body (Authorization bearer required) |
| POST | /upload | Multipart form upload (`file` field) |
| GET | /f/{id}/{filename} | Download (chunk reassembled, checksum header) |

## Configuration
Flags (env var in parentheses):
- `-public` (PUBLIC_URL) default: http://localhost:8222 (informational)
- `-data` (DATA_DIR) default: data
- `-port` (PORT) default: 8222
- `-debug` (DEBUG) default: true
- `-max-file` (MAX_FILE) default: 104857600 (100MB)
- `-max-total` (MAX_TOTAL) default: 10737418240 (10GB) – enforced via pruning
- `-min-per-gig` (MIN_PER_GIG) default: 30 (reserved for future retention policies)
- `-upload-secret` (UPLOAD_SECRET) default: password
- `-max-chunk` (MAX_CHUNK) default: 104857600 (100MB)

Constraints:
- `MAX_CHUNK <= MAX_FILE`
- `MAX_TOTAL >= MAX_FILE`

## Environment Example
```bash
export UPLOAD_SECRET=secret123
export MAX_FILE=$((200*1024*1024))      # 200MB per file
export MAX_CHUNK=$((32*1024*1024))      # 32MB chunks
export MAX_TOTAL=$((2*1024*1024*1024))  # 2GB total cap (pruning oldest first)
./share
```

## Metadata Storage
Each upload directory: `data/<id>/`
Files:
- `chunk-00000.gz`, `chunk-00001.gz`, ... (gzip-compressed ordered chunks)
- `meta` (newline-delimited fields):
  1. Original filename
  2. Total size (bytes)
  3. Chunk count
  4. UTC RFC3339 timestamp
  5. SHA-256 hex checksum of original content

## Pruning
After each successful upload the service sums directory sizes. If total exceeds `MAX_TOTAL`, it removes whole upload directories starting from the oldest (by meta file mtime) until under the limit.

## Testing
```bash
go test -v ./...
```
Test coverage includes:
- Config validation (size & relationships)
- Chunked PUT multi-chunk path, exact boundary conditions
- Overflow rejection mid-stream
- Multipart upload
- Reassembly correctness
- Download checksum integrity
- Pruning logic (oldest removal)

## Security Notes
- Bearer token required for all uploads when `UPLOAD_SECRET` set (default is weak: change it)
- Filenames sanitized to basename only
- Basic hardening headers: CSP `default-src 'self'`, X-Content-Type-Options, X-Frame-Options, Referrer-Policy
- No directory listing or enumeration endpoints

## Roadmap
- Optional static web UI (React/Tailwind) via embed
- Range request / partial download support
- Integrity re-verification on download (currently trust-only)
- Configurable retention strategies beyond size (age weighting)
- Optional client-side encryption layer
- E2E tests and GitHub Actions CI

## Contributing
1. Fork & branch: `feat/your-change`
2. Write code + tests (must pass `go test ./...`)
3. Open PR describing rationale & behavior

## License
TBD – Add a LICENSE file before production deployment.
