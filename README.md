# trml-go

BYOS (Bring Your Own Server) backend for the [TRMNL](https://trmnl.com/) e-paper display, written in Go.

## Quick Start

```bash
go build ./cmd/trml-go && ./trml-go
```

Point your TRMNL device's server URL to `http://<host>:2300`. The device registers automatically on first poll.

## CLI Flags

Flags override matching `TRML_*` environment variables.

| Flag | Env | Default | Description |
|---|---|---|---|
| `-addr` | `TRML_ADDR` | `:2300` | HTTP listen address |
| `-public-url` | `TRML_PUBLIC_URL` | (empty) | Public base URL; uses Host header if unset |
| `-refresh-rate` | `TRML_REFRESH_RATE` | `300` | Default poll interval in seconds (15-3600) |
| `-screenshot-url` | `TRML_SCREENSHOT_URL` | (empty) | URL to capture periodically; empty disables the ticker |
| `-screenshot-every` | `TRML_SCREENSHOT_EVERY` | `60s` | Capture interval (minimum 15s) |
| `-screenshot-mac` | `TRML_SCREENSHOT_MAC` | (empty) | Target device MAC; empty uses the first registered device |

## Docker

`restart: unless-stopped`. Set `TRML_SCREENSHOT_URL` at BarkVisor `GET /display/home`.

```bash
TRML_SCREENSHOT_URL=http://host.docker.internal:7777/display/home docker compose up --build
```

Image: `ghcr.io/<user>/trml-go:latest` — published automatically on push to main. Supports `linux/amd64` and `linux/arm64`.

## Web Dashboard

Built-in React SPA served at `/`.

## Screenshot Endpoint

Captures any web page via headless Chromium and pushes it to the TRMNL.

```
POST /api/devices/{mac}/screenshot
Content-Type: application/json

{"url": "http://<ha-host>:8123/lovelace/trmnl-view?kiosk"}
```

### Home Assistant Integration

1. Create a dedicated Lovelace dashboard view for your TRMNL (weather, calendar, todos).
2. Make it accessible without login by adding to `configuration.yaml`:

```yaml
homeassistant:
  auth_providers:
    - type: trusted_networks
      trusted_networks:
        - <your-local-subnet>/24
        - 127.0.0.1
      trusted_users:
        <your-local-subnet>/24: "<your-user-id>"
      allow_bypass_login: true
    - type: homeassistant
```

3. Restart Home Assistant.
4. Set up a `rest_command` in `configuration.yaml`:

```yaml
rest_command:
  push_trmnl:
    url: "http://trml-go:2300/api/devices/{{ mac }}/screenshot"
    method: POST
    headers:
      content-type: "application/json"
    payload: '{"url": "http://<ha-host>:8123/lovelace/trmnl-view?kiosk"}'
```

5. Create an automation to push on a schedule:

```yaml
alias: Push TRMNL dashboard
trigger:
  - platform: time_pattern
    minutes: "/5"
action:
  - service: rest_command.push_trmnl
    data:
      mac: "AABBCCDDEEFF"
```

Adjust the URL to match your HA hostname and Lovelace view slug. The `?kiosk` query parameter hides the HA header bar.

## API

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/devices` | List all devices |
| `GET` | `/api/devices/{mac}` | Get device status |
| `PUT`/`POST` | `/api/devices/{mac}/image` | Upload custom image |
| `DELETE` | `/api/devices/{mac}/image` | Clear custom image |
| `POST` | `/api/devices/{mac}/screenshot` | Screenshot URL via Chromium |
| `POST` | `/api/devices/{mac}/refresh-rate` | Set poll interval |
| `GET` | `/api/devices/{mac}/preview.png` | Current screen as PNG |
