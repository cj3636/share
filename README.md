# Share

Lightweight chunked file upload microservice in Go. Provides authenticated streaming uploads over PUT or multipart POST. Large files are written to disk in compressed chunks (gzip) with a configurable maximum chunk size.

## Status
Experimental – API surface intentionally small. Download/reassembly endpoint not yet exposed (helper exists internally). Original richer UI/static serving removed in this trimmed build; roadmap below lists potential reintroductions.

## Features
- Streaming chunked uploads (PUT /filename)
- Multipart form uploads (POST /upload with field `file`)
- Configurable maximum file size (`MAX_FILE`) and chunk size (`MAX_CHUNK`)
- Validation: `MAX_CHUNK` must be <= `MAX_FILE`
- Per-upload bearer token authentication
- Gzip compression per chunk on disk (chunk-00000.gz, ...)
- Minimal security headers (CSP, nosniff, X-Frame-Options, Referrer-Policy)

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
Response (201):
```json
{"id":"ab12cd34","name":"large.bin","size":1234567,"chunks":5}
```
A metadata file is stored at: `data/<id>/meta`

## Configuration
Flags (env var in parentheses):
- `-public` (PUBLIC_URL) default: http://localhost:8222 (informational)
- `-data` (DATA_DIR) default: data
- `-port` (PORT) default: 8222
- `-debug` (DEBUG) default: true
- `-max-file` (MAX_FILE) default: 104857600 (100MB)
- `-max-total` (MAX_TOTAL) default: 10737418240 (10GB placeholder, not enforced yet)
- `-min-per-gig` (MIN_PER_GIG) default: 30 (reserved for future retention logic)
- `-upload-secret` (UPLOAD_SECRET) default: password
- `-max-chunk` (MAX_CHUNK) default: 104857600 (100MB)

Constraints:
- `MAX_CHUNK <= MAX_FILE`
- `MAX_TOTAL >= MAX_FILE`

## Environment Example
```bash
export UPLOAD_SECRET=secret123
export MAX_FILE=$((200*1024*1024))      # 200MB
export MAX_CHUNK=$((32*1024*1024))      # 32MB chunks
./share
```

## Reassembly (internal helper)
The project includes an internal helper `reassembleFile(dir, writer)` that concatenates and decompresses chunk files in order. A future download endpoint may expose this as a single stream.

## Testing
```bash
go test -v ./...
```
Coverage focuses on:
- Config validation (size constraints)
- PUT streaming multi-chunk path
- Enforcement after boundary overflow
- Multipart upload handling
- Reassembly correctness
- Exact chunk boundary edge case

## Security Notes
- Bearer token required for all uploads when `UPLOAD_SECRET` is set (default: password – change this!)
- Filenames sanitized to base name only
- CSP: `default-src 'self'`
- Limited in scope: no user enumeration, no listing API

## Roadmap
- Public download endpoint with on-the-fly reassembly
- Optional static UI reintroduction (React/Tailwind) via embed
- Automatic retention / total storage pruning using `MAX_TOTAL` & `MIN_PER_GIG`
- Checksum / integrity metadata
- Optional client-side encryption
- Range requests for partial downloads

## Contributing
1. Fork & branch: `feat/my-change`
2. Update / add tests (`go test ./...` must pass)
3. Open PR with concise description & rationale

## License
TBD – add an appropriate LICENSE file before production use.
