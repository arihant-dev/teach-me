# ─── Stage 1: build web frontend ─────────────────────────────────────────────
FROM node:20-alpine AS web-builder
WORKDIR /app/web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# ─── Stage 2: build Go binary ────────────────────────────────────────────────
FROM golang:1.25-alpine AS go-builder
WORKDIR /app

# Download deps first (cached layer)
COPY go.mod go.sum ./
RUN go mod download

# Copy source and pre-built web assets
COPY . .
COPY --from=web-builder /app/web/dist ./web/dist

ARG VERSION=dev
ARG COMMIT=none
ARG DATE=unknown

RUN CGO_ENABLED=0 go build \
    -ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.date=${DATE}" \
    -o /teach-me ./cmd/teachme

# ─── Stage 3: minimal runtime image ──────────────────────────────────────────
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
COPY --from=go-builder /teach-me /usr/local/bin/teach-me

EXPOSE 7337
ENTRYPOINT ["teach-me"]
CMD ["serve"]
