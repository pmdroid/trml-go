# trml-go — Agent Guide

## Entry point

`cmd/trml-go/main.go` — CLI flags, server initialization.

## Build & test

```bash
go build ./cmd/trml-go
go test ./internal/render/...
```

No CGO. No formatter/linter config.

## Package layout

| Package | Role |
|---|---|
| `internal/device` | `Device`, `DeviceStatus`, `BatteryPercent` |
| `internal/render` | Constants (`Width=800, Height=480`), `Screen()`, `EncodeBMP1`, `NormalizeToBMP` |
| `internal/server` | BYOS handlers + JSON API handlers + route registration |
| `internal/screenshot` | Global chromedp `Client`, requires `chromium` on PATH |

## SPA embed

`//go:embed all:dist` in `web/embed.go` — `web/dist/` must be committed for
`go build` to work without bun/Node. Rebuild: `cd web && bun install && bun run build`.

## Docker & CI

`Dockerfile`: 3-stage (bun → go → debian-bookworm-slim + chromium).
`.github/workflows/docker.yml`: pushes to `ghcr.io/<owner>/trml-go` on `main` and `v*` tags.

## Battery percent

`device.BatteryPercent(voltage)` — Li-ion range: 3.0V = 0%, 4.2V = 100%.

## Screenshot

`POST /api/devices/{mac}/screenshot` — requires `chromium` binary on PATH.
Chromedp client initialized lazily and reused across calls.
