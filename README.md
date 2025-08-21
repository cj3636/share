# Share (Go + Vite)

A fast, minimalist file sharing service with a modern dark UI, built with Go and React (Vite + Tailwind). It supports single and chunked uploads, immutable hashed assets, and precompressed static delivery (Brotli/Gzip) with strong security headers.

<p align="left">
  <a href="#">
    <img alt="Go" src="https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white" />
  </a>
  <a href="#">
    <img alt="Vite" src="https://img.shields.io/badge/Vite-7.x-646CFF?logo=vite&logoColor=white" />
  </a>
  <a href="#">
    <img alt="React" src="https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black" />
  </a>
  <a href="#">
    <img alt="TailwindCSS" src="https://img.shields.io/badge/Tailwind-4.x-06B6D4?logo=tailwindcss&logoColor=white" />
  </a>
  <a href="#">
    <img alt="License" src="https://img.shields.io/badge/license-TBD-lightgrey" />
  </a>
</p>

## Features
- Chunked and single uploads, with size limits
- Auto-cleanup based on size and time (minutes per gigabyte)
- Dark, minimalist UI with drag-and-drop, progress bar, QR code, clipboard copy, previews
- Immutable, hashed assets with precompression (.br, .gz) and content negotiation
- Strong security headers, MIME detection, gzip storage
- Embedded static files via Go 1.16+ `embed`

---

## Quickstart

### Prerequisites
- Go 1.22+
- Node 20+ (for UI builds)

### Dev mode (Windows PowerShell 7)
The workspace is configured so npm commands run from root by adding `--prefix ui`.

```powershell
# Install UI deps and build once
npm ci --prefix ui
npm run build --prefix ui

# Run Go tests
go test -v ./...

# Start the server
go build -o share.exe .
./share.exe -debug=true
# Browse: http://localhost:8222/
```

### Dev mode (Vite dev server + Go API)
Vite proxy forwards API calls to Go at :8222.

```bash
# Terminal A - Go API
GOFLAGS= go run . -debug=true

# Terminal B - Vite dev server
npm ci --prefix ui
npm run dev --prefix ui
# Browse: http://localhost:5173/ (assets served by Vite)
```

### Production build
```bash
# Build UI, run tests, and produce binary
./build.sh prod
# or on Windows PowerShell
bash ./build.sh prod

# Run
./share -public http://localhost:8222 -data ./data -port 8222 -upload-secret password
```

### Docker
Multi-stage Dockerfile builds the UI and statically linked Go binary.

```bash
# Build image
docker build -t share:latest .

# Run container
docker run --rm -p 8222:8222 \
  -e PUBLIC_URL="http://localhost:8222" \
  -e DATA_DIR="/data" \
  -e UPLOAD_SECRET="password" \
  -v $(pwd)/data:/data \
  share:latest
```

---

## Configuration
Configurable via flags (CLI) or env (Docker). Defaults shown in parentheses.

Flags:
- `-public` string: Public URL to use ("http://localhost:8222")
- `-data` string: Data directory ("data")
- `-port` string: Port ("8222")
- `-debug` bool: Debug logging (true)
- `-max-file` int64: Max bytes per file (100000000)
- `-max-total` int64: Max total bytes (10000000000)
- `-min-per-gig` float64: Minutes per gigabyte for auto-deletion (30)
- `-upload-secret` string: Upload bearer token ("password")

Docker env:
- `PUBLIC_URL`, `DATA_DIR`, `PORT`, `MAX_FILE`, `MAX_TOTAL`, `MIN_PER_GIG`, `DEBUG`, `UPLOAD_SECRET`

---

## API

### Upload
- PUT `/{filename}`
- POST `/upload` (form-data, field: `file`)

Examples:
```bash
# PUT
curl -X PUT \
  -H "Authorization: Bearer YOUR_SECRET" \
  --data-binary @file.txt \
  http://localhost:8222/file.txt

# POST
curl -X POST \
  -H "Authorization: Bearer YOUR_SECRET" \
  -F "file=@document.pdf" \
  http://localhost:8222/upload
```

### Download
- GET `/{id}/{filename}` (HTML detail page with preview)
- GET `/1/{id}/{filename}` (raw content)

### Utility
- GET `/delete/{id}` — delete by ID
- GET `/exists/{id}/{filename}` — JSON exists check

---

## UI Development
- Tech: React 19, Vite 7, Tailwind v4
- Tailwind entry: `ui/src/index.css` with `@import "tailwindcss";`
- Vite base path `/static/`; build outputs to `static/` (embedded by Go)
- Precompression: Brotli (.br) and Gzip (.gz) for assets
- Dev server: `vite.config.js` proxies `/upload`, `/download`, `/exists` to `http://localhost:8222`

---

## Security
- Headers: CSP (`default-src 'self'`), X-Content-Type-Options, X-Frame-Options, X-XSS-Protection, Referrer-Policy
- Upload auth: Bearer token required when `-upload-secret` is set (default: "password")
- MIME detection and nosniff
- Input/path sanitization; ASCII checks for previews

---

## Performance
- Immutable hashed assets with `Cache-Control: public, max-age=31536000, immutable`
- Content negotiation (br > gzip > raw) for `/static/*`
- All stored files gzipped on disk
- Chunked uploads for large files

---

## Testing
```bash
# Run all tests
go test -v ./...

# Coverage
go test -cover ./...

# Benchmarks
go test -bench=.
```

---

## Project Layout
```
static/         # Built UI + precompressed assets (embedded)
ui/             # React + Vite + Tailwind UI source
main.go         # Server, embedding, routes, static negotiation
utils.go        # Helpers (naming, validation)
main_test.go    # Test suite
Dockerfile      # Multi-stage (UI + Go)
build.sh        # Build UI, run tests, produce binary
launch.sh       # Env-driven launcher
```

---

## Troubleshooting
- “UI looks unstyled”: hard-refresh/clear cache. Ensure `ui/src/index.css` contains `@import "tailwindcss";` and rebuild (`npm run build --prefix ui`).
- “Static not found/404”: ensure Vite `base: '/static/'`, and UI built into `static/`.
- “Wrong MIME or encoding”: static handler negotiates `.br/.gz`; verify assets exist under `static/assets/*.(br|gz)`.
- Windows paths: run `npm` with `--prefix ui` from repo root.

---

## Roadmap
- E2E encryption (optional per-upload)
- OpenAPI spec + typed client
- CI/CD (lint, test, release)
- PWA/service worker

---

## License
TBD. Add a LICENSE file appropriate to your distribution.
