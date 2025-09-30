# syntax=docker/dockerfile:1

# 1) Build UI assets
FROM node:20-alpine AS ui
WORKDIR /app
COPY ui/package.json ui/package-lock.json ./ui/
RUN npm ci --prefix ui
COPY ui ./ui
RUN npm run build --prefix ui

# 2) Build Go server with embedded static assets
FROM golang:1.22-alpine AS builder
RUN apk add --no-cache git ca-certificates build-base
WORKDIR /app
# Copy entire repo, but replace static/ with the built UI from previous stage
COPY . .
COPY --from=ui /app/static ./static
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o /out/share .

# 3) Runtime image
FROM alpine:3.20
RUN apk add --no-cache ca-certificates && adduser -D -H app
USER app
WORKDIR /home/app
EXPOSE 8222
VOLUME ["/data"]
ENV PUBLIC_URL="http://localhost:8222" \
    DATA_DIR="/data" \
    PORT="8222" \
    MAX_FILE="100000000" \
    MAX_TOTAL="10000000000" \
    MIN_PER_GIG="30" \
    DEBUG="false" \
    UPLOAD_SECRET="password"
COPY --from=builder /out/share /usr/local/bin/share
ENTRYPOINT ["/usr/local/bin/share"]
CMD ["-public", "${PUBLIC_URL}", "-data", "${DATA_DIR}", "-port", "${PORT}", "-max-file", "${MAX_FILE}", "-max-total", "${MAX_TOTAL}", "-min-per-gig", "${MIN_PER_GIG}", "-upload-secret", "${UPLOAD_SECRET}"]
