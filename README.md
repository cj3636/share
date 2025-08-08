# File Sharing Service

A modern, secure file sharing service built in Go, inspired by transfer.sh with enhanced security features and modern Go practices.

## 🚀 Project Status

**Phase 1: Codebase Cleanup & Modernization - ✅ COMPLETED**
- ✅ Deprecated functions replaced with modern equivalents
- ✅ Comprehensive error handling implemented
- ✅ Modern Go idioms and best practices applied
- ✅ Full test battery with 25+ test functions
- ✅ Security headers and validation

## 📋 Features

### Current Features
- **Secure File Upload/Download** - PUT/POST endpoints with authentication
- **Multiple Upload Modes** - Single file and chunked uploads
- **File Management** - Automatic cleanup based on size and age
- **Security Headers** - CSP, XSS protection, frame options
- **Random Name Generation** - Multiple modes (text, numeric, word, secret)
- **File Type Detection** - MIME type detection and validation
- **Compression** - Gzip compression for storage efficiency
- **Size Limits** - Configurable per-file and total storage limits

### Security Features
- Content Security Policy (CSP)
- XSS Protection headers
- Frame options (clickjacking protection)
- Input validation and sanitization
- Upload authentication with bearer tokens
- File type validation

## 🏗️ Architecture

```
├── main.go           # Core server logic and HTTP handlers
├── utils.go          # Utility functions for name generation and validation
├── main_test.go      # Comprehensive test battery (25+ tests)
├── static/           # Web assets (gzipped)
├── data/             # File storage directory
└── docs/             # Documentation
```

## 🛠️ Installation & Setup

### Prerequisites
- Go 1.20+ (for modern standard library functions)
- Git

### Quick Start

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd file-sharing-service
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Run tests**
   ```bash
   go test -v          # Run all tests
   go test -cover      # Run with coverage
   go test -bench=.    # Run benchmarks
   ```

4. **Build and run**
   ```bash
   go build -o share
   ./share
   ```

### Configuration Options

```bash
./share [options]
  -data string         Data directory (default "data")
  -debug               Enable debug mode (default true)
  -max-file int        Max bytes per file (default 100000000)
  -max-total int       Max total bytes (default 10000000000)
  -min-per-gig float   Minutes per gigabyte for auto-deletion (default 30)
  -port string         Server port (default "8222")
  -public string       Public URL to use
  -upload-secret string Secret required for uploads (default "password")
```

## 📡 API Endpoints

### Upload Files

**PUT** `/filename.ext`
```bash
curl -X PUT \
  -H "Authorization: Bearer YOUR_SECRET" \
  --data-binary @file.txt \
  http://localhost:8222/file.txt
```

**POST** `/upload`
```bash
curl -X POST \
  -H "Authorization: Bearer YOUR_SECRET" \
  -F "file=@document.pdf" \
  http://localhost:8222/upload
```

### Download Files

**GET** `/id/filename`
```bash
curl http://localhost:8222/abc123/document.pdf
```

### Management

**GET** `/delete/id` - Delete a file
**GET** `/exists/id/filename` - Check if file exists

## 🧪 Testing

The project includes a comprehensive test battery with 25+ test functions covering:

### Test Categories
- **Utility Functions** - Name generation, validation, hashing
- **HTTP Handlers** - Upload, download, static file serving
- **Security** - Header validation, input sanitization
- **File Operations** - Size calculation, type detection
- **Error Handling** - Edge cases and invalid inputs
- **Performance** - Benchmark tests for critical functions
- **Integration** - End-to-end workflows

### Running Tests

```bash
# Run all tests
go test -v

# Run specific test
go test -v -run TestRandomName

# Run with coverage
go test -cover

# Run benchmarks
go test -bench=.

# Run security tests
go test -v -run TestSecurity
```

## 🔒 Security

### Authentication
- Bearer token authentication for uploads
- Configurable upload secret
- Input validation and sanitization

### Headers
- `Content-Security-Policy: default-src 'self'`
- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `X-XSS-Protection: 1; mode=block`
- `Referrer-Policy: no-referrer`

### File Safety
- File type validation
- Size limits (per-file and total)
- Name sanitization
- Automatic cleanup of temporary files

## 📊 Performance

- **Gzip Compression** - All stored files are compressed
- **Efficient Random Generation** - Cryptographically secure seeded randomness
- **Chunked Uploads** - Support for large file uploads
- **Concurrent Safe** - Thread-safe upload handling with mutexes

## 🔧 Development

### Code Quality
- Modern Go practices (Go 1.20+ features)
- Comprehensive error handling
- Proper resource cleanup
- Structured logging
- Type safety

### Project Structure
```
main.go           # 1197 lines - Core server logic
utils.go          # 305 lines  - Utility functions  
main_test.go      # 400+ lines - Test battery
static/           # Web assets (icons, CSS, JS)
data/             # File storage
```

## 📈 Roadmap

### Phase 1: ✅ Codebase Cleanup & Modernization (COMPLETED)
- ✅ Audit and remove deprecated functions
- ✅ Implement modern Go idioms
- ✅ Add comprehensive error handling
- ✅ Create full test battery
- ✅ Security headers and validation

### Phase 2: 🔄 Feature Parity with transfer.sh (IN PROGRESS)
- [ ] File encryption/decryption (AES256, GPG)
- [ ] Enhanced file metadata tracking
- [ ] File versioning and backup
- [ ] Grouped file/folder uploads
- [ ] Server-side GPG key management

### Phase 3: 📊 API Modernization
- [ ] OpenAPI specification
- [ ] RESTful API design
- [ ] Consistent error responses
- [ ] API versioning

### Phase 4: 🛡️ Advanced Security & Cryptography
- [ ] End-to-end encryption
- [ ] Password-protected uploads
- [ ] GPG signature verification
- [ ] Enhanced authentication

### Phase 5: 📚 Documentation & Deployment
- [ ] Complete API documentation
- [ ] Docker improvements
- [ ] CI/CD pipeline
- [ ] Cross-platform builds

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass: `go test -v`
6. Submit a pull request

### Code Style
- Follow Go conventions and `gofmt`
- Add tests for new functions
- Handle errors appropriately
- Use structured logging
- Document public functions

## 📝 License

[Add your license information here]

## 🆘 Support

For issues and questions:
1. Check the test suite for examples
2. Review the security headers implementation
3. See the configuration options above
4. Submit an issue with reproduction steps
