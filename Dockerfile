# Stage 1: build the React SPA
FROM oven/bun:1.3.14-alpine AS web
WORKDIR /src/web
COPY web/package.json web/bun.lock ./
RUN bun install --frozen-lockfile
COPY web/ ./
RUN bun run build

# Stage 2: build the Go binary
FROM golang:1.26-alpine AS go-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY web/embed.go ./web/
COPY --from=web /src/web/dist ./web/dist/
RUN CGO_ENABLED=0 go build -o /trml-go ./cmd/trml-go

# Stage 3: final image with Chromium
FROM alpine:3.21
RUN apk add --no-cache chromium ca-certificates
RUN adduser -D trml
USER trml
WORKDIR /home/trml
COPY --from=go-build /trml-go .
EXPOSE 2300
ENTRYPOINT ["./trml-go"]
